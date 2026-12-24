package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// A machine's memory on virtax 0.1.19 has at most 64 layers, one for each capture, and every point holds all the
// layers below its own. So layers can only go from the top, and points come in chapters. A chapter that is over keeps its
// first point only; the layers of the others melt into one before the next point is taken, which leaves two layers for a
// chapter. When the layers run out, all chapters become one old one in the same way: the past gets coarser, not shorter.
// shortcut: a point a second fills them in 11 minutes, then all that is one step. The virtax after 0.1.19 merges the layers
// under a machine's own points too: then thin out the points instead.
const (
	mostLayers = 58
	perChapter = 30
)

// Points, from old to new. late are those that came too late to be used. They stay until their chapter goes: virtax merges the
// layer of a point as soon as it is removed, the next capture waits for that, and then it is late too, and so on.
type chapters struct{ old, firsts, now, late []string }

func (c *chapters) layers() int { return 2*len(c.old) + 2*len(c.firsts) + len(c.now) + len(c.late) }

// room makes room for the next point: it says which points must go, and whether that is the whole past. squeeze ends the
// chapter early.
func (c *chapters) room(squeeze bool) (gone []string, over bool) {
	if n := len(c.now) + len(c.late); n == 0 || n < perChapter && c.layers() < mostLayers && !squeeze {
		return nil, false
	}
	gone, c.late = c.late, nil
	if len(c.now) == 0 {
		return gone, false
	}
	c.firsts, gone, c.now = append(c.firsts, c.now[0]), append(gone, c.now[1:]...), nil
	if c.layers()+2 <= mostLayers {
		return gone, false
	}
	c.old, gone, c.firsts = append(c.old, c.firsts[0]), append(gone, c.firsts[1:]...), nil
	if c.layers()+2 <= mostLayers {
		return gone, false
	}
	gone, c.old = append(gone, c.old...), nil
	return gone, true
}

// kept is how many of the last packets for the server can be sent again.
const kept = 1 << 16

// A recorder carries packets between the world and the machine and writes both ways down.
type recorder struct {
	token    []byte
	to       *unix.SockaddrInet4
	tun, udp int
	in       uint64
	ring     [kept][]byte
	mu       sync.Mutex
	rec      recording
	file     *os.File
	log      *bufio.Writer
	parts    []part
	used     int64 // bytes in all parts
	limit    int64
	skip     bool     // the part being written is too large by itself: it is lost, up to the next point
	gone     []string // points whose part of the log is gone
	err      error
	packets  uint64
	bytes    uint64
	heardTo  map[uint64]uint64 // for each thread: up to where its answers are here
	acked    map[uint64]uint64
	asked    uint64      // how often the gate was asked to shut
	failed   int         // how many captures in a row virtax did not take: it may be out of layers
	crowded  bool        // it has been said that the server has had as many threads as are recorded
	late     bool        // the gate opened before the capture came: the point is not at the place it was meant for
	ended    chan uint64 // the server dies of this signal, or has ended (0)
	shutAt   time.Time
	shut     []time.Duration // how long each capture kept the world waiting
}

// A part is one file of the log. It begins just before a point, so the oldest part can go without hurting the others.
type part struct {
	number int
	bytes  int64
	points []string
}

func (r *recorder) note(x entry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	size := int64(entryHead + len(x.body))
	r.bytes += uint64(size)
	if r.skip {
		return
	}
	if err := x.write(r.log); err != nil && r.err == nil {
		r.err = err
	}
	r.parts[len(r.parts)-1].bytes += size
	for r.used += size; r.used > r.limit; {
		if len(r.parts) > 1 {
			r.dropPart()
			continue
		}
		fmt.Fprintf(os.Stderr, "whodunit: the log since the last snapshot is larger than its limit of %.3g GB: it is lost, up to the next snapshot\n", float64(r.limit)/1e9)
		r.gone = append(r.gone, r.parts[0].points...)
		r.used, r.parts[0].bytes, r.parts[0].points, r.skip = 0, 0, nil, true
		r.log.Reset(r.file)
		if err := r.file.Truncate(0); err != nil && r.err == nil {
			r.err = err
		}
	}
}

func (r *recorder) dropPart() {
	p := r.parts[0]
	if p.number == 1 {
		fmt.Fprintf(os.Stderr, "whodunit: the log is at its limit of %.3g GB: from now on its oldest part goes, and with it that part of the past\n", float64(r.limit)/1e9)
	}
	if err := os.Remove(r.rec.part(p.number)); err != nil && r.err == nil {
		r.err = err
	}
	r.used -= p.bytes
	r.gone = append(r.gone, p.points...)
	r.parts = r.parts[1:]
}

// turn begins a new part of the log.
func (r *recorder) turn() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	next := 1
	if n := len(r.parts); n > 0 {
		next = r.parts[n-1].number + 1
		if err := errors.Join(r.log.Flush(), r.file.Close()); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(r.rec.part(next), os.O_CREATE|os.O_WRONLY|os.O_EXCL|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	r.file, r.log, r.skip = f, bufio.NewWriterSize(f, 1<<20), false
	r.parts = append(r.parts, part{number: next})
	return nil
}

func (r *recorder) flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.log.Flush(); err != nil && r.err == nil {
		r.err = err
	}
	return r.err
}

func (r *recorder) say(m message) { unix.Sendto(r.udp, m.encode(r.token), 0, r.to) }

func (r *recorder) serve(done <-chan struct{}) error {
	buf := make([]byte, 65536)
	flushed := time.Now()
	for {
		select {
		case <-done:
			return r.flush()
		default:
		}
		fds := []unix.PollFd{{Fd: int32(r.tun), Events: unix.POLLIN}, {Fd: int32(r.udp), Events: unix.POLLIN}}
		if _, err := unix.Poll(fds, 100); err != nil && err != unix.EINTR {
			return err
		}
		if fds[0].Revents != 0 {
			for i := 0; i < 64; i++ {
				n, err := unix.Read(r.tun, buf)
				if err != nil {
					break
				}
				if n < 20 || buf[0]>>4 != 4 {
					continue
				}
				p := append([]byte(nil), buf[:n]...)
				r.in++
				r.ring[r.in%kept] = p
				r.note(entry{'I', time.Now().UnixNano(), r.in, 0, p})
				r.say(message{kind: 'D', a: r.in, body: p})
			}
		}
		if fds[1].Revents != 0 {
			for i := 0; i < 64; i++ {
				n, from, err := unix.Recvfrom(r.udp, buf, 0)
				if err != nil {
					break
				}
				if f, ok := from.(*unix.SockaddrInet4); !ok || f.Addr != r.to.Addr {
					continue
				}
				if m, ok := decode(buf[:n], r.token); ok {
					r.heard(m)
				}
			}
		}
		if time.Since(flushed) > 200*time.Millisecond {
			if err := r.flush(); err != nil {
				return fmt.Errorf("the log cannot be written: %w", err)
			}
			flushed = time.Now()
		}
	}
}

func (r *recorder) heard(m message) {
	switch m.kind {
	case 'E':
		r.packets++
		r.note(entry{'E', time.Now().UnixNano(), m.b, m.a, append([]byte(nil), m.body...)})
		unix.Write(r.tun, m.body)
	case 'O':
		r.mu.Lock()
		if !r.shutAt.IsZero() {
			r.shut, r.shutAt = append(r.shut, time.Since(r.shutAt)), time.Time{}
		}
		r.late = r.late || m.c == 1
		r.mu.Unlock()
		r.note(entry{'O', time.Now().UnixNano(), m.a, m.b, nil})
	case 'X':
		r.mu.Lock()
		to := r.heardTo[m.a]
		r.mu.Unlock()
		if m.b != to {
			if m.b > to {
				r.say(message{'Y', m.a, to, 1, nil})
			}
			return
		}
		r.note(entry{'X', time.Now().UnixNano(), m.a, m.b, append([]byte(nil), m.body...)})
		to += uint64(len(m.body))
		r.mu.Lock()
		r.heardTo[m.a] = to
		r.mu.Unlock()
		if to-r.acked[m.a] > shimRing/8 {
			r.acked[m.a] = to
			r.say(message{'Y', m.a, to, 0, nil})
		}
	case 'Z':
		select {
		case r.ended <- m.a:
		default:
		}
	case 'L':
		if r.in-min(r.in, m.a) >= kept {
			r.err = errors.New("the machine has missed more packets than are kept")
			return
		}
		for n := m.a + 1; n <= r.in; n++ {
			r.say(message{kind: 'D', a: n, body: r.ring[n%kept]})
		}
	}
}

// ask sends one message to an agent and waits for the answer of a kind. A shut gate's answer must be to this very message:
// one that came twice would give the next point the place of the last.
func ask(c *net.UDPConn, token []byte, m message, kind byte, within time.Duration) (message, error) {
	buf := make([]byte, 65536)
	for end := time.Now().Add(within); time.Now().Before(end); {
		if _, err := c.Write(m.encode(token)); err != nil && !errors.Is(err, syscall.ECONNREFUSED) {
			return message{}, err
		}
		c.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		for {
			n, err := c.Read(buf)
			if errors.Is(err, os.ErrDeadlineExceeded) {
				break
			}
			if err != nil {
				time.Sleep(10 * time.Millisecond) // nobody listens there yet
				break
			}
			if got, ok := decode(buf[:n], token); ok && got.kind == kind && (kind != 'S' || got.c>>1 == m.a) {
				return got, nil
			}
		}
	}
	return message{}, fmt.Errorf("the agent does not answer at %s", c.RemoteAddr())
}

func dial(address string) (*net.UDPConn, error) {
	return net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(address), Port: agentPort})
}

func recordMain(args []string) error {
	fs := flag.NewFlagSet("record", flag.ExitOnError)
	machine := fs.String("machine", "", "the machine the server runs in")
	every := fs.Duration("every", time.Second, "take a snapshot this often")
	length := fs.Duration("for", 0, "stop after this long (0: until interrupted)")
	dir := fs.String("dir", "recording", "where the recording goes")
	limit := fs.Float64("log", 4, "how many GB the log may take; when it is full, its oldest part goes")
	fs.Parse(args)
	if *machine == "" || fs.NArg() == 0 || *limit <= 0 {
		return errors.New("usage: whodunit record -machine ID [flags] -- SERVER [ARGS]")
	}
	rec := recording{Machine: *machine, ID: strings.ToLower(rand.Text()), Token: make([]byte, tokenSize), Command: fs.Args(), dir: *dir}
	if len(rec.parts()) > 0 {
		return fmt.Errorf("%s holds a recording already: whodunit forget -dir %s, or give another -dir", *dir, *dir)
	}
	rand.Read(rec.Token)
	address, err := addressOf(*machine)
	if err != nil {
		return err
	}
	tun, err := openTUN(worldSide) // before the server starts: without root it would run for nothing
	if err != nil {
		return err
	}
	if err := startAgent(rec); err != nil {
		return err
	}
	c, err := dial(address)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := rec.save(); err != nil {
		return err
	}
	r := &recorder{token: rec.Token, tun: tun, to: &unix.SockaddrInet4{Port: agentPort, Addr: [4]byte(net.ParseIP(address).To4())}, rec: rec, limit: int64(*limit * 1e9), ended: make(chan uint64, 1), heardTo: map[uint64]uint64{}, acked: map[uint64]uint64{}}
	if err := r.turn(); err != nil {
		return err
	}
	defer func() { r.file.Close() }()
	if r.udp, err = udpSocket(0); err != nil {
		return err
	}
	hello, err := ask(c, rec.Token, message{kind: 'Q'}, 'R', 5*time.Second)
	if err != nil {
		return err
	}
	r.in = hello.a
	r.say(message{kind: 'Q'}) // from now on the agent speaks to the recorder's socket

	quit, served := make(chan struct{}), make(chan error, 1)
	go func() { served <- r.serve(quit) }()
	if err := warm(rec); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *length > 0 {
		ctx, stop = context.WithTimeout(ctx, *length)
		defer stop()
	}
	taken := captures(ctx, r, c, *every, served)
	close(quit)
	err = <-served
	fmt.Printf("%d snapshots; %d packets in, %d out, %.1f MB of log\n", taken, r.in, r.packets, float64(r.bytes)/1e6)
	if slices.Sort(r.shut); len(r.shut) > 0 {
		fmt.Printf("the server heard nothing for %d ms at a snapshot (median), %d ms at worst\n", r.shut[len(r.shut)/2].Milliseconds(), r.shut[len(r.shut)-1].Milliseconds())
	}
	return err
}

// warm takes a point and lets it go, before the server has clients. The first point copies all the memory in use, which
// can take seconds; those after it copy only what has changed.
func warm(rec recording) error {
	memory, err := memoryOf(rec.Machine)
	if err != nil {
		return err
	}
	if why, err := tight(room(memory)); err != nil || why != "" {
		return nil // captures says so, and the server is recorded without points
	}
	id, err := takePoint(rec.Machine, rec.ID)
	if err == nil {
		removePoints([]string{id})
	}
	return err
}

// room is what must be free in the pool before a point is taken: enough for two.
func room(memory uint64) int64 { return int64(2*memory + 2<<30) }

// takePoint has virtax take a point. What it is of, a recording or the point that a copy began at, is on its label.
func takePoint(machine, of string) (id string, err error) {
	var p named
	if err := vxJSON(&p, "machine", "capture", machine, "--name", "whodunit", "--label", label+"="+of); err != nil {
		return "", err
	}
	if _, err := vx(nil, "point", "wait", p.ID); err != nil {
		removePoints([]string{p.ID})
		return "", err
	}
	return p.ID, nil
}

// captures takes a point at once and then every so often, each at a place in the recording that is exact: the gate is shut
// first. It says where the server is after the first point, so nothing a client does is older than the recording.
func captures(ctx context.Context, r *recorder, c *net.UDPConn, every time.Duration, served chan error) (taken int) {
	next := time.NewTimer(0)
	defer next.Stop()
	memory, err := memoryOf(r.rec.Machine)
	if err != nil {
		fmt.Fprintln(os.Stderr, "whodunit:", err)
		return 0
	}
	full := ""
	var past chapters
	for n, died := 0, uint64(0); died == 0; n++ {
		if n == 1 {
			fmt.Printf("recording %s: the server is at %s, a snapshot every %s\n", r.rec.Machine, serverSide, every)
		}
		select {
		case <-ctx.Done():
			return taken
		case err := <-served:
			served <- err
			return taken
		case died = <-r.ended:
			if died == 0 {
				fmt.Fprintln(os.Stderr, "whodunit: the server has ended, and with it the recording")
				return taken
			}
			fmt.Fprintf(os.Stderr, "whodunit: the server dies of %s: one last snapshot, where it failed\n", unix.SignalName(unix.Signal(died)))
			defer ask(c, r.token, message{kind: 'Z'}, 'Z', time.Second)
		case <-next.C:
			next.Reset(every)
		}
		r.mu.Lock()
		gone := r.gone
		r.gone = nil
		r.mu.Unlock()
		removePoints(gone)
		gone, over := past.room(r.failed > 1)
		if over {
			fmt.Fprintln(os.Stderr, "whodunit: the recording starts over: virtax holds no more layers of this machine's memory, so the past up to here goes")
		}
		removePoints(gone)

		// A full pool stops every disk, the recorded server's too. So whodunit stops first.
		need := room(memory)
		if full != "" {
			need *= 2 // go on only when it is worth it
		}
		why, err := tight(need)
		if err != nil {
			why = fmt.Sprintf("nobody can say how full the storage is (%v)", err)
		}
		if (why == "") != (full == "") {
			if why != "" {
				fmt.Fprintf(os.Stderr, "whodunit: NO MORE SNAPSHOTS: %s. The server runs on and its packets are recorded; snapshots go on when there is room\n", why)
			} else {
				fmt.Fprintln(os.Stderr, "whodunit: there is room again: snapshots go on")
			}
		}
		if full = why; full != "" {
			continue
		}

		if err := r.turn(); err != nil {
			fmt.Fprintln(os.Stderr, "whodunit: the log cannot be written:", err)
			return taken
		}
		p, err := r.capture(c)
		if err != nil {
			fmt.Fprintln(os.Stderr, "whodunit: no snapshot this time:", err)
			if errors.Is(err, errLate) {
				past.late = append(past.late, p)
			}
			continue
		}
		taken++
		past.now = append(past.now, p)
	}
	return taken
}

var errLate = errors.New("virtax took it too late, the server did not wait for it")

// capture takes one point and notes it. A late one it only names, with errLate.
func (r *recorder) capture(c *net.UDPConn) (id string, err error) {
	r.mu.Lock()
	r.shutAt, r.late = time.Now(), false
	r.mu.Unlock()
	r.asked++
	s, err := ask(c, r.token, message{kind: 'H', a: r.asked}, 'S', time.Second)
	if err != nil {
		return "", err
	}
	at := time.Now().UnixNano()
	if id, err = takePoint(r.rec.Machine, r.rec.ID); err != nil {
		r.failed++
		return "", err
	}
	r.failed = 0
	r.mu.Lock()
	late := r.late
	r.mu.Unlock()
	if late {
		return id, errLate
	}
	here := stop{ID: id, Still: s.c&1 == 1}
	json.Unmarshal(s.body, &here.standing)
	if !r.complete(here.At) {
		fmt.Fprintln(os.Stderr, "whodunit: some of the server's answers did not arrive; this snapshot cannot end a replay")
		here.Still = false
	}
	if len(here.At) == 0 {
		fmt.Fprintln(os.Stderr, "whodunit: the server did not load the shim (is it a static program?): no answer about it can be proven")
	}
	if len(here.At) == shimSlots && !r.crowded {
		r.crowded = true
		fmt.Fprintf(os.Stderr, "whodunit: the server has had %d threads, the most that are recorded. What later ones are told is not recorded: where it matters a replay ends differently, and then no line is named\n", shimSlots)
	}
	body, _ := json.Marshal(here)
	r.mu.Lock()
	last := &r.parts[len(r.parts)-1]
	last.points = append(last.points, id)
	r.mu.Unlock()
	r.note(entry{'P', at, s.a, s.b, body})
	return id, nil
}

func removePoints(all []string) {
	for _, p := range all {
		if _, err := vx(nil, "point", "remove", p); err != nil && !strings.Contains(err.Error(), "no such") {
			fmt.Fprintln(os.Stderr, "whodunit:", err)
		}
	}
}

// A pool is virtax's storage, as vx cluster pool shows it.
type pool struct {
	Volumes []struct {
		Size uint64 `json:"size"`
		By   []struct {
			Node   string `json:"node"`
			Handed uint64 `json:"handed"`
			Used   uint64 `json:"used"`
		} `json:"by"`
	} `json:"volumes"`
}

// room is how much more fits before virtax lets the writes of running machines wait. Each worker keeps free 5% of what
// it was handed and of what is not handed out yet, at least 64 GiB and at most half. The fullest worker counts.
func (p pool) room() int64 {
	least := int64(math.MaxInt64)
	handed, used := map[string]uint64{}, map[string]uint64{}
	var left uint64
	for _, v := range p.Volumes {
		left += v.Size
		for _, by := range v.By {
			handed[by.Node] += by.Handed
			used[by.Node] += by.Used
			left -= min(left, by.Handed)
		}
	}
	for node := range handed {
		all := handed[node] + left
		least = min(least, int64(all)-int64(used[node])-int64(min(max(all/20, 64<<30), all/2)))
	}
	return least
}

const workerStorage = "/var/lib/virtax/storage"

// tight says why no more points may be taken, or nothing. One point takes at most the machine's memory and what was
// written to its disk since the last one; there must be room for two.
func tight(need int64) (string, error) {
	var p pool
	if err := vxJSON(&p, "cluster", "pool"); err != nil {
		return "", err
	}
	if room := p.room(); room < need {
		return fmt.Sprintf("the storage pool has %.1f GiB left before virtax makes disks wait, and %.1f are needed", float64(room)/(1<<30), float64(need)/(1<<30)), nil
	}
	// A worker's own disk must keep 20 GiB or 2% free. It can be seen only when whodunit runs on the worker.
	var s unix.Statfs_t
	if unix.Statfs(workerStorage, &s) == nil {
		size := uint64(s.Bsize)
		if room := int64(s.Bavail*size) - int64(max(20<<30, s.Blocks*size/50)); room < need {
			return fmt.Sprintf("the worker's own disk has %.1f GiB left before virtax makes disks wait, and %.1f are needed", float64(room)/(1<<30), float64(need)/(1<<30)), nil
		}
	}
	return "", nil
}

func memoryOf(machine string) (uint64, error) {
	var m struct {
		Shape struct {
			Memory uint64 `json:"memory"`
		} `json:"shape"`
	}
	err := vxJSON(&m, "machine", "get", machine)
	return m.Shape.Memory, err
}

// complete waits until all answers up to a standing are here.
func (r *recorder) complete(at []uint64) bool {
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		missing := false
		for i, want := range at {
			r.mu.Lock()
			to := r.heardTo[uint64(i)]
			r.mu.Unlock()
			if to < want {
				missing = true
				r.say(message{'Y', uint64(i), to, 1, nil})
			}
		}
		if !missing {
			return true
		}
	}
	return false
}

const notRecorded = "whodunit: not recorded:"

// startAgent copies this program into the machine and starts the server under it.
func startAgent(rec recording) error {
	self, err := os.Open("/proc/self/exe")
	if err != nil {
		return err
	}
	defer self.Close()
	if err := put(rec.Machine, program, "755", self); err != nil {
		return err
	}
	// The token goes in by the standard input, so that it is on no command line.
	start := append([]string{"machine", "exec", "--no-terminal", "--input", rec.Machine, "--", "sh", "-c",
		`read -r WHODUNIT_TOKEN; export WHODUNIT_TOKEN; mkdir -p /run/whodunit; setsid whodunit agent -- "$@" >/run/whodunit/log 2>&1 </dev/null &
		for i in 1 2 3 4 5 6 7 8 9 10; do sleep 0.3; grep -qE "not recorded:|ended" /run/whodunit/log && break; done; cat /run/whodunit/log`, "sh"}, rec.Command...)
	out, err := vx(strings.NewReader(hex.EncodeToString(rec.Token)+"\n"), start...)
	if err != nil {
		return err
	}
	if !strings.Contains(out, "the server runs") || strings.Contains(out, "the server ended") {
		return fmt.Errorf("the server did not start: %s", out)
	}
	_, calls, _ := strings.Cut(out, notRecorded)
	calls, _, _ = strings.Cut(calls, "\n")
	if calls = strings.TrimSpace(calls); calls != "" {
		fmt.Fprintf(os.Stderr, "whodunit: the server can call %s. What these answer is not recorded: where it matters a replay ends differently, and then no line is named\n", calls)
	}
	return nil
}

// forgetMain removes a recording with its points, also one that a killed recorder had no time to write down, and what
// killed questions left.
func forgetMain(args []string) error {
	fs := flag.NewFlagSet("forget", flag.ExitOnError)
	dir := fs.String("dir", "recording", "the recording")
	fs.Parse(args)
	rec, all, err := openRecording(*dir)
	if err != nil {
		return err
	}
	sweep(all)
	var there struct {
		Points []named `json:"points"`
	}
	if err := vxJSON(&there, "point", "list", "--label", label+"="+rec.ID); err != nil {
		return err
	}
	for _, p := range there.Points {
		removePoints([]string{p.ID})
	}
	// Only what whodunit wrote: the directory may be somebody's.
	for _, path := range rec.parts() {
		os.Remove(path)
	}
	os.Remove(*dir + "/about.json")
	os.Remove(*dir)
	return nil
}
