package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// Between the recorder (or a replayer) and the agent in the machine, over UDP. Every message is the recording's
// token, one letter, three numbers and a body. The token keeps other machines on the network out of the server.
//
//	recorder  D n         the nth packet for the server
//	          Q           who are you: answered by R
//	          H k         shut the gate: the kth capture comes; answered by S
//	          Y t o again the answers of thread t are here up to o; again is 1 when the rest must be sent again
//	          W e         say again what the server in a fork said after its eth packet
//	          T           let the server in a fork run on its own, the gate still shut; answered by T
//	          N _ _ time  end the server in a fork and start its command again, a little before time; answered by N at time, when the
//	                      new one waits for clients where the old one did
//	          Z           the last point of a dying server is taken: let it die; answered by Z
//	          G _ _ time  open the gate of a fork; its clock starts at time (0: runs on)
//	agent     E e n       the eth packet the server said, when it had been given n
//	          R n e fork  what it has let in and out; fork is 1 in a machine started from a point; the body is a standing
//	          S n e c     the gate is shut, at exactly this place; c is 2k, plus 1 when all the server's threads stand still
//	          X t o       answers thread t has had, from offset o
//	          O n e late  the gate is open again; late is 1 when no capture came while it was shut
//	          L n         a packet is missing: send again from n+1
//	          Z signal    the server stands where it failed and waits for its last point; 0: it has ended
const (
	tokenSize = 8
	headSize  = tokenSize + 1 + 24
	agentPort = 7000
	mtu       = 1350
)

type message struct {
	kind    byte
	a, b, c uint64
	body    []byte
}

func (m message) encode(token []byte) []byte {
	b := make([]byte, headSize, headSize+len(m.body))
	copy(b, token)
	b[tokenSize] = m.kind
	binary.LittleEndian.PutUint64(b[tokenSize+1:], m.a)
	binary.LittleEndian.PutUint64(b[tokenSize+9:], m.b)
	binary.LittleEndian.PutUint64(b[tokenSize+17:], m.c)
	return append(b, m.body...)
}

func decode(b, token []byte) (m message, ok bool) {
	if len(b) < headSize || string(b[:tokenSize]) != string(token) {
		return m, false
	}
	m.kind = b[tokenSize]
	m.a = binary.LittleEndian.Uint64(b[tokenSize+1:])
	m.b = binary.LittleEndian.Uint64(b[tokenSize+9:])
	m.c = binary.LittleEndian.Uint64(b[tokenSize+17:])
	m.body = b[headSize:]
	return m, true
}

// An entry is one thing in the recording's log, in the order the recorder saw them.
//
//	I n         a packet for the server
//	E n e       a packet the server said, its eth, when it had been given n
//	X t o       answers that thread t of the server had from the outside, from offset o (shim.go)
//	P n e       a point was taken at exactly this place; the body is a stop
//	O n e       the machine ran on after the point at n, e
type entry struct {
	kind byte
	time int64
	n, e uint64
	body []byte
}

const entryHead = 1 + 8 + 8 + 8 + 4

func (x entry) write(w io.Writer) error {
	var h [entryHead]byte
	h[0] = x.kind
	binary.LittleEndian.PutUint64(h[1:], uint64(x.time))
	binary.LittleEndian.PutUint64(h[9:], x.n)
	binary.LittleEndian.PutUint64(h[17:], x.e)
	binary.LittleEndian.PutUint32(h[25:], uint32(len(x.body)))
	if _, err := w.Write(h[:]); err != nil {
		return err
	}
	_, err := w.Write(x.body)
	return err
}

// readLog gives out the entries of a log, each good until the next, until do has seen enough. A last entry cut short by a crash is left out.
func readLog(r io.Reader, do func(entry) (enough bool)) error {
	in := bufio.NewReaderSize(r, 1<<17)
	body := make([]byte, 1<<16)
	for n := 0; ; n++ {
		var h [entryHead]byte
		if _, err := io.ReadFull(in, h[:]); errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil
		} else if err != nil {
			return err
		}
		size := binary.LittleEndian.Uint32(h[25:])
		if size > uint32(len(body)) {
			return fmt.Errorf("the log is damaged after %d entries", n)
		}
		if _, err := io.ReadFull(in, body[:size]); err != nil {
			return nil
		}
		if do(entry{h[0], int64(binary.LittleEndian.Uint64(h[1:])), binary.LittleEndian.Uint64(h[9:]), binary.LittleEndian.Uint64(h[17:]), body[:size]}) {
			return nil
		}
	}
}

// A recording is a directory: about.json, and the log in parts, log-000001 and on. A part begins just before a point.
type recording struct {
	Machine string   `json:"machine"`
	ID      string   `json:"id"` // the label of its points
	Token   []byte   `json:"token"`
	Command []string `json:"command"`
	dir     string
}

func (r recording) part(n int) string { return filepath.Join(r.dir, fmt.Sprintf("log-%06d", n)) }

// parts lists the parts there are, the oldest first. Those before them went because the log has a limit.
func (r recording) parts() []string {
	all, _ := filepath.Glob(filepath.Join(r.dir, "log-*"))
	slices.Sort(all)
	return all
}

// each gives out all entries, each good until the next, and goes on with the next part when do has seen enough of one.
func (r recording) each(do func(entry) (enough bool)) error {
	for _, path := range r.parts() {
		f, err := os.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			continue // the recorder has just let it go
		} else if err != nil {
			return err
		}
		err = readLog(f, do)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func (r recording) save() error {
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.dir, "about.json"), b, 0o600)
}

func openRecording(dir string) (recording, []place, error) {
	r := recording{dir: dir}
	b, err := os.ReadFile(filepath.Join(dir, "about.json"))
	if err != nil {
		return r, nil, fmt.Errorf("no recording in %s: %w", dir, err)
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, nil, err
	}
	all, err := places(r.each)
	return r, all, err
}

// A place is a point in the recording: the machine's memory at the moment n packets had gone in and e had come out.
type place struct {
	n, e    uint64
	at      int64 // when the gate was shut for it
	resumed int64 // when the live machine's gate opened again
	stop
	copied *copied // the point is one of a copy that was given the recording up to here
}

// A copied says how a copy stood when it had been given the recording up to a place. Its kernel picks its own numbers, and can have
// said more than the real one had.
type copied struct {
	e     uint64 // the packets the copy had said
	sides map[conn]side
}

// A stop is what is known of the server at a point.
type stop struct {
	ID    string `json:"id"`
	Still bool   `json:"still"` // it stood still
	standing
}

// places finds the points in a log. A part has at most one, and it is near the beginning.
func places(log func(func(entry) bool) error) (all []place, err error) {
	var open entry // the last O
	err = log(func(x entry) bool {
		switch x.kind {
		case 'O':
			open = x
		case 'P':
			p := place{n: x.n, e: x.e, at: x.time, resumed: x.time}
			if json.Unmarshal(x.body, &p.stop) == nil {
				all = append(all, p)
			}
		default:
			return false
		}
		if len(all) == 0 {
			return false
		}
		p := &all[len(all)-1]
		known := open.n == p.n && open.e == p.e && open.time > p.at
		if known {
			p.resumed = open.time
		}
		return known
	})
	return all, err
}

// A window is what happened between two points.
type window struct {
	from, to place
	log      []entry
	sides    map[conn]side // how far each connection was at its beginning
	free     bool          // something was left out, so a copy need not say what the real server said
}

// between reads a window out of a log.
// shortcut: a window is held in memory; replay it as it is read when windows outgrow that.
func between(log func(func(entry) bool) error, from, to place) (*window, error) {
	w := &window{from: from, to: to, sides: map[conn]side{}}
	if from.copied != nil {
		w.sides = maps.Clone(from.copied.sides)
	}
	var ins uint64
	over := false // the next point has been seen too: all that belongs to the window came before
	err := log(func(x entry) bool {
		switch x.kind {
		case 'P':
			over = over || x.n > to.n || x.n == to.n && x.e > to.e
			return over
		case 'I':
			if x.n <= from.n || x.n > to.n {
				return over
			}
			ins++
		case 'E':
			if x.e <= from.e {
				if from.copied == nil {
					w.before(x)
				}
				return over
			}
			if x.e > to.e {
				return over
			}
		case 'X':
			if x.n >= uint64(len(to.At)) || x.e >= to.At[x.n] || (x.n < uint64(len(from.At)) && x.e+uint64(len(x.body)) <= from.At[x.n]) {
				return over
			}
		default:
			return over
		}
		x.body = bytes.Clone(x.body)
		w.log = append(w.log, x)
		return over
	})
	if err == nil && ins != to.n-from.n {
		err = fmt.Errorf("the log has only %d of the %d packets between %s and %s", ins, to.n-from.n, clockTime(from.at), clockTime(to.at))
	}
	return w, err
}

// each gives out the window's entries like a log.
func (w *window) each(do func(entry) bool) error {
	for _, x := range w.log {
		do(x)
	}
	return nil
}

// without is the window as it would have been without one client, and says how many packets that takes away. The answers that
// the real server had do not fit it any more, so a copy that gets it must find its own.
func (w *window) without(who [6]byte) (*window, uint64) {
	left, gone := &window{from: w.from, to: w.to, sides: maps.Clone(w.sides), free: true}, uint64(0)
	left.to.At = nil
	var out []uint64 // the numbers of the packets that are left out
	for _, x := range w.log {
		if x.kind == 'X' {
			continue
		}
		s, ok := parse(x.body, x.kind == 'E')
		if ok && s.addr == [4]byte(who[:4]) && s.port == binary.BigEndian.Uint16(who[4:]) {
			if x.kind == 'I' {
				gone++
				out = append(out, x.n)
			}
			continue
		}
		before, _ := slices.BinarySearch(out, x.n+1) // the server can have said this before it was given the last of them
		x.n -= uint64(before)
		left.log = append(left.log, x)
	}
	left.to.n -= gone
	return left, gone
}

// before learns from what the server said up to the window how far each connection was.
func (w *window) before(x entry) {
	s, ok := parse(x.body, true)
	if !ok || s.flags&rst != 0 {
		return
	}
	d := w.sides[s.conn]
	if s.flags&syn != 0 || !d.said || before(d.sent, s.end()) {
		d.sent, d.said = s.end(), true
	}
	if t := saidAt(x.body, s.head); t != 0 {
		d.echo = t
	}
	w.sides[s.conn] = d
}
