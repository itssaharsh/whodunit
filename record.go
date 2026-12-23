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

// mostPoints is how many points one recording takes. A machine's memory on virtax 0.1.19 has at most 64 layers, one
// for each capture, and every point holds all the layers below its own: removing the oldest points frees none of them.
// shortcut: a recording ends its points here; chapters (keep each chapter's first point, drop the rest) when longer ones matter.
const mostPoints = 60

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
	log      *bufio.Writer
	err      error
	packets  uint64
	bytes    uint64
	heardTo  map[uint64]uint64 // for each thread: up to where its answers are here
	acked    map[uint64]uint64
	shutAt   time.Time
	shut     []time.Duration // how long each capture kept the world waiting
}

func (r *recorder) note(x entry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := x.write(r.log); err != nil && r.err == nil {
		r.err = err
	}
	r.bytes += uint64(entryHead + len(x.body))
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

// ask sends one message to an agent and waits for the answer of a kind.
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
			if got, ok := decode(buf[:n], token); ok && got.kind == kind {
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
	every := fs.Duration("every", time.Second, "take a point this often")
	length := fs.Duration("for", 0, "stop after this long (0: until interrupted)")
	dir := fs.String("dir", "recording", "where the recording goes")
	fs.Parse(args)
	if *machine == "" || fs.NArg() == 0 {
		return errors.New("usage: whodunit record -machine ID [flags] -- SERVER [ARGS]")
	}
	rec := recording{Machine: *machine, Token: make([]byte, tokenSize), Command: fs.Args(), dir: *dir}
	if _, err := os.Stat(rec.logPath()); err == nil {
		return fmt.Errorf("%s holds a recording already: whodunit forget -dir %s, or give another -dir", *dir, *dir)
	}
	rand.Read(rec.Token)
	address, err := addressOf(*machine)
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
	f, err := os.OpenFile(rec.logPath(), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	r := &recorder{token: rec.Token, to: &unix.SockaddrInet4{Port: agentPort, Addr: [4]byte(net.ParseIP(address).To4())}, log: bufio.NewWriterSize(f, 1<<20), heardTo: map[uint64]uint64{}, acked: map[uint64]uint64{}}
	if r.udp, err = udpSocket(0); err != nil {
		return err
	}
	if r.tun, err = openTUN(worldSide); err != nil {
		return err
	}
	hello, err := ask(c, rec.Token, message{kind: 'Q'}, 'R', 5*time.Second)
	if err != nil {
		return err
	}
	r.in = hello.a
	r.say(message{kind: 'Q'}) // from now on the agent speaks to the recorder's socket

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *length > 0 {
		ctx, stop = context.WithTimeout(ctx, *length)
		defer stop()
	}
	quit, served := make(chan struct{}), make(chan error, 1)
	go func() { served <- r.serve(quit) }()
	fmt.Printf("recording %s: the server is at %s, a point every %s\n", *machine, serverSide, *every)

	taken := captures(ctx, r, c, *machine, *every, served)
	close(quit)
	err = <-served
	fmt.Printf("%d points; %d packets in, %d out, %.1f MB of log\n", taken, r.in, r.packets, float64(r.bytes)/1e6)
	if slices.Sort(r.shut); len(r.shut) > 0 {
		fmt.Printf("the server heard nothing for %d ms at a point (median), %d ms at worst\n", r.shut[len(r.shut)/2].Milliseconds(), r.shut[len(r.shut)-1].Milliseconds())
	}
	return err
}

// captures takes a point every so often, each at a place in the recording that is exact: the gate is shut first.
func captures(ctx context.Context, r *recorder, c *net.UDPConn, machine string, every time.Duration, served chan error) (taken int) {
	next := time.NewTicker(every)
	defer next.Stop()
	for {
		select {
		case <-ctx.Done():
			return taken
		case err := <-served:
			served <- err
			return taken
		case <-next.C:
		}
		r.mu.Lock()
		r.shutAt = time.Now()
		r.mu.Unlock()
		s, err := ask(c, r.token, message{kind: 'H'}, 'S', time.Second)
		if err != nil {
			fmt.Fprintln(os.Stderr, "whodunit: no point this time:", err)
			continue
		}
		at := time.Now().UnixNano()
		var p named
		if err := vxJSON(&p, "machine", "capture", machine, "--name", "whodunit"); err != nil {
			fmt.Fprintln(os.Stderr, "whodunit: no point this time:", err)
			continue
		}
		here := stop{ID: p.ID, Still: s.c == 1}
		json.Unmarshal(s.body, &here.standing)
		if !r.complete(here.At) {
			fmt.Fprintln(os.Stderr, "whodunit: some of the server's answers did not arrive; this point cannot end a replay")
			here.Still = false
		}
		if len(here.At) == 0 {
			fmt.Fprintln(os.Stderr, "whodunit: the server did not load the shim (is it a static program?): no answer about it can be proven")
		}
		body, _ := json.Marshal(here)
		r.note(entry{'P', at, s.a, s.b, body})
		taken++
		if _, err := vx(nil, "point", "wait", p.ID); err != nil {
			fmt.Fprintln(os.Stderr, "whodunit: a point failed:", err)
			continue
		}
		if taken == mostPoints {
			fmt.Fprintf(os.Stderr, "whodunit: that was the last of %d points; packets are still recorded\n", taken)
			next.Stop()
		}
	}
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
		sleep 0.5; cat /run/whodunit/log`, "sh"}, rec.Command...)
	out, err := vx(strings.NewReader(hex.EncodeToString(rec.Token)+"\n"), start...)
	if err != nil {
		return err
	}
	if !strings.Contains(out, "the server runs") || strings.Contains(out, "the server ended") {
		return fmt.Errorf("the server did not start: %s", out)
	}
	return nil
}

// forgetMain removes a recording and its points.
func forgetMain(args []string) error {
	fs := flag.NewFlagSet("forget", flag.ExitOnError)
	dir := fs.String("dir", "recording", "the recording")
	fs.Parse(args)
	rec, log, err := openRecording(*dir)
	if err != nil {
		return err
	}
	for _, p := range places(log) {
		if _, err := vx(nil, "point", "remove", p.ID); err != nil && !strings.Contains(err.Error(), "no such") {
			fmt.Fprintln(os.Stderr, "whodunit:", err)
		}
	}
	// Only what whodunit wrote: the directory may be somebody's.
	os.Remove(rec.logPath())
	os.Remove(*dir + "/about.json")
	os.Remove(*dir)
	return nil
}
