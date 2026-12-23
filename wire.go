package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Between the recorder (or a replayer) and the agent in the machine, over UDP. Every message is the recording's
// token, one letter, three numbers and a body. The token keeps other machines on the network out of the server.
//
//	recorder  D n         the nth packet for the server
//	          Q           who are you: answered by R
//	          H           shut the gate: a capture comes; answered by S
//	          Y t o again the answers of thread t are here up to o; again is 1 when the rest must be sent again
//	          T           let the server in a fork run on its own, the gate still shut; answered by T
//	          G _ _ time  open the gate of a fork; its clock starts at time (0: runs on)
//	agent     E e n       the eth packet the server said, when it had been given n
//	          R n e fork  what it has let in and out; fork is 1 in a machine started from a point; the body is a standing
//	          S n e still the gate is shut, at exactly this place; still is 1 when all the server's threads stand still
//	          X t o       answers thread t has had, from offset o
//	          O n e       the gate is open again
//	          L n         a packet is missing: send again from n+1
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

// readLog reads a whole log. A last entry cut short by a crash is left out.
// shortcut: the log is held in memory, read by window when recordings outgrow it.
func readLog(r io.Reader) ([]entry, error) {
	var log []entry
	in := bufio.NewReaderSize(r, 1<<20)
	for {
		var h [entryHead]byte
		if _, err := io.ReadFull(in, h[:]); errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return log, nil
		} else if err != nil {
			return nil, err
		}
		size := binary.LittleEndian.Uint32(h[25:])
		if size > 1<<16 {
			return nil, fmt.Errorf("the log is damaged after %d entries", len(log))
		}
		x := entry{h[0], int64(binary.LittleEndian.Uint64(h[1:])), binary.LittleEndian.Uint64(h[9:]), binary.LittleEndian.Uint64(h[17:]), make([]byte, size)}
		if _, err := io.ReadFull(in, x.body); err != nil {
			return log, nil
		}
		log = append(log, x)
	}
}

// A recording is a directory: about.json, and the log.
type recording struct {
	Machine string   `json:"machine"`
	Token   []byte   `json:"token"`
	Command []string `json:"command"`
	dir     string
}

func (r recording) logPath() string { return filepath.Join(r.dir, "log") }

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

func openRecording(dir string) (recording, []entry, error) {
	r := recording{dir: dir}
	b, err := os.ReadFile(filepath.Join(dir, "about.json"))
	if err != nil {
		return r, nil, fmt.Errorf("no recording in %s: %w", dir, err)
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, nil, err
	}
	f, err := os.Open(r.logPath())
	if err != nil {
		return r, nil, err
	}
	defer f.Close()
	log, err := readLog(f)
	return r, log, err
}

// A place is a point in the recording: the machine's memory at the moment n packets had gone in and e had come out.
type place struct {
	n, e    uint64
	at      int64 // when the gate was shut for it
	resumed int64 // when the live machine's gate opened again
	stop
}

// A stop is what is known of the server at a point.
type stop struct {
	ID    string `json:"id"`
	Still bool   `json:"still"` // it stood still
	standing
}

func places(log []entry) (all []place) {
	open := map[[2]uint64]int64{}
	for _, x := range log {
		if x.kind == 'O' {
			open[[2]uint64{x.n, x.e}] = x.time
		}
	}
	for _, x := range log {
		if x.kind == 'P' {
			p := place{n: x.n, e: x.e, at: x.time, resumed: open[[2]uint64{x.n, x.e}]}
			if json.Unmarshal(x.body, &p.stop) != nil {
				continue
			}
			if p.resumed == 0 {
				p.resumed = p.at
			}
			all = append(all, p)
		}
	}
	return all
}
