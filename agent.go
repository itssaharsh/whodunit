package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	runDir      = "/run/whodunit"
	lastFile    = runDir + "/last"
	feedFile    = runDir + "/feed"
	carriedFile = "/sys/kernel/virtax/restored"
	holdAtMost  = 500 * time.Millisecond // nobody waits longer than this for a capture that is late
	dieAtMost   = 3 * time.Second        // a dying server waits this long for its last point
	early       = 3 * time.Second        // a server that starts anew in a copy has this long before the first packet
)

var pidFile = runDir + "/pid"

// An agent stands between the server and everybody else, inside the machine. It counts what it lets in and out, and
// the counts live in its memory: so a point of the machine knows by itself which packet comes next.
type agent struct {
	token     []byte
	tun, udp  int
	clock     int
	in, out   uint64
	said      [1 << 12][]byte // in a fork: the last packets the server said, to say again
	seen      *uint64         // in, where a debugger's script can read it
	peer      unix.Sockaddr
	shut      bool
	held      uint64 // the number of the recorder's word that shut it
	shutSince int64  // on the monotonic clock
	shutTime  int64  // on the wall clock
	fork      bool
	still     bool     // every thread of the server stood still when the gate was shut
	at        []uint64 // how many bytes of answers each had had then
	turn      uint64   // and how many answers all of them
	shim      *shim
	page      *comeback
	carried   uint64 // how often this memory was carried into a new machine
	resumes   uint64 // how often it went on after a capture
	ahead     int64  // in a fork: its wall clock minus its monotonic clock
	asked     uint64 // the last gap told, and when
	askedAt   int64
	host      string // the machine's name at the last capture
	ended     chan error
	diedAt    int64 // on the monotonic clock
	server    *os.Process
	anew      atomic.Bool // in a fork: the server is ended and starts once more
	ready     atomic.Bool // and now waits for clients where the first one did
	ports     []string
}

func agentMain(args []string) error {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	fs.Parse(args)
	command := fs.Args()
	if len(command) == 0 {
		return errors.New("agent: which command is the server?")
	}
	token, err := hex.DecodeString(os.Getenv("WHODUNIT_TOKEN"))
	if err != nil || len(token) != tokenSize {
		return errors.New("agent: WHODUNIT_TOKEN is not a token")
	}
	os.Unsetenv("WHODUNIT_TOKEN")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}
	a := &agent{token: token, page: openComeback()}
	if a.udp, err = udpSocket(agentPort); err != nil { // before anything is changed that another agent and its server use
		return fmt.Errorf("port %d: %w: does the server of an earlier recording still run here? Stop it first", agentPort, err)
	}
	a.carried, a.resumes = a.counts()
	if a.seen, err = shared(lastFile); err != nil {
		return err
	}
	if a.shim, err = makeShim(); err != nil {
		return fmt.Errorf("the shim: %w", err)
	}
	if a.clock, err = clockWatch(); err != nil {
		return err
	}
	a.ended = make(chan error, 1)
	started := make(chan error)
	go func() {
		// The server gets a network of its own whose only way out is the device. The thread that made it is
		// never given back.
		runtime.LockOSThread()
		if err := func() error {
			if err := unix.Unshare(unix.CLONE_NEWNET); err != nil {
				return err
			}
			if err := loopbackUp(); err != nil {
				return err
			}
			var err error
			a.tun, err = openTUN(serverSide)
			return err
		}(); err != nil {
			started <- err
			return
		}
		a.run(command, started)
	}()
	if err := <-started; err != nil {
		return err
	}
	fmt.Println("whodunit: the server runs:", strings.Join(command, " "))
	runtime.LockOSThread()
	return a.serve()
}

// run starts the server and waits for its end; in a copy that is told so (N) it does that once more, without the shim: the new
// server asks its own kernel.
func (a *agent) run(command []string, started chan<- error) {
	start := func(env ...string) (*exec.Cmd, error) {
		cmd := exec.Command(command[0], command[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		cmd.Env = append(os.Environ(), env...)
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return cmd, os.WriteFile(pidFile, []byte(fmt.Sprintln(cmd.Process.Pid)), 0o644)
	}
	cmd, err := start("LD_PRELOAD=" + shimFile)
	if err != nil {
		started <- err
		return
	}
	a.server = cmd.Process
	started <- nil
	time.Sleep(200 * time.Millisecond) // its libraries are there by then
	fmt.Println(notRecorded, strings.Join(missedBy(cmd.Process.Pid), ", "))
	err = cmd.Wait()
	if a.anew.Load() {
		if cmd, err = start(); err == nil {
			go func() {
				for !slices.Equal(listening(cmd.Process.Pid), a.ports) {
					time.Sleep(10 * time.Millisecond)
				}
				a.ready.Store(true)
			}()
			err = cmd.Wait()
		}
	}
	a.ended <- err
}

// listening says where TCP servers wait for clients in the network of a process.
func listening(pid int) (all []string) {
	for _, kind := range []string{"tcp", "tcp6"} {
		b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/net/%s", pid, kind))
		for line := range strings.Lines(string(b)) {
			if f := strings.Fields(line); len(f) > 3 && f[3] == "0A" {
				all = append(all, f[1])
			}
		}
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// A comeback is the page in which virtax tells a machine, before its processors run again, that it went on after a
// capture or was carried into a new machine. Only the start of its layout is relied on, and only in version 1.
type comeback struct {
	magic    [8]byte
	version  uint32
	why      uint32
	sequence uint64 // carried
	time     uint64
	random   [64]byte
	knows    uint32
	reserved uint32
	resumes  uint64
}

// openComeback gives nil when there is no such page to be read. Then the agent waits for virtax's guest module to set
// the clock, which comes later.
func openComeback() *comeback {
	f, err := os.Open("/dev/mem")
	if err != nil {
		return nil
	}
	defer f.Close()
	b, err := unix.Mmap(int(f.Fd()), 0xd0000, os.Getpagesize(), unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		return nil
	}
	if c := (*comeback)(unsafe.Pointer(&b[0])); string(c.magic[:]) == "virtaxcb" && c.version == 1 {
		return c
	}
	return nil
}

func (a *agent) counts() (carried, resumes uint64) {
	if a.page != nil {
		return atomic.LoadUint64(&a.page.sequence), atomic.LoadUint64(&a.page.resumes)
	}
	b, err := os.ReadFile(carriedFile)
	if err == nil {
		fmt.Sscan(string(b), &carried)
	}
	return carried, 0
}

func (a *agent) say(m message) {
	if a.peer != nil {
		unix.Sendto(a.udp, m.encode(a.token), 0, a.peer)
	}
}

func (a *agent) isFork() uint64 {
	if a.fork {
		return 1
	}
	return 0
}

func (a *agent) serve() error {
	buf := make([]byte, 65536)
	for {
		fds := []unix.PollFd{{Fd: int32(a.udp), Events: unix.POLLIN}, {Fd: int32(a.clock), Events: unix.POLLIN}, {Fd: int32(a.tun), Events: unix.POLLIN}}
		if a.shut {
			fds = fds[:2]
		}
		wait := 10 // the shim wakes nobody, so the agent looks
		if a.fork && a.shim.top() || a.shut {
			wait = 1
		}
		if _, err := unix.Poll(fds, wait); err != nil && err != unix.EINTR {
			return err
		}
		// This first: it is how the agent learns that it now runs in another machine.
		if a.page != nil {
			if carried, resumes := a.counts(); carried != a.carried || resumes != a.resumes {
				a.wentOn(carried)
				a.resumes = resumes
			}
		}
		if fds[1].Revents != 0 {
			rearm(a.clock)
			if a.page == nil {
				carried, _ := a.counts()
				a.wentOn(carried)
			} else if a.fork {
				a.setClock(now(unix.CLOCK_MONOTONIC) + a.ahead) // virtax's guest module has set it to today
			}
		}
		if a.shut && !a.fork && now(unix.CLOCK_MONOTONIC)-a.shutSince > int64(holdAtMost) {
			a.open(1)
		}
		if !a.fork && a.peer != nil {
			a.shim.drain(a.say)
		}
		if died := atomic.LoadUint32(&a.shim.died); died != 0 && !a.fork && atomic.LoadUint32(&a.shim.letGo) == 0 {
			if a.diedAt == 0 {
				a.diedAt = now(unix.CLOCK_MONOTONIC)
				fmt.Println("whodunit: the server dies:", unix.SignalName(unix.Signal(died)))
			}
			a.say(message{kind: 'Z', a: uint64(died)})
			if now(unix.CLOCK_MONOTONIC)-a.diedAt > int64(dieAtMost) {
				atomic.StoreUint32(&a.shim.letGo, 1)
			}
		}
		select {
		case err := <-a.ended:
			for range 3 { // nobody asks for this one again
				a.say(message{kind: 'Z'})
			}
			return fmt.Errorf("the server ended: %w", err)
		default:
		}
		if fds[0].Revents != 0 {
			for i := 0; i < 64; i++ {
				n, from, err := unix.Recvfrom(a.udp, buf, 0)
				if err != nil {
					break
				}
				if m, ok := decode(buf[:n], a.token); ok {
					a.heard(m, from)
				}
			}
		}
		if len(fds) == 3 && fds[2].Revents != 0 {
			for i := 0; i < 64 && !a.shut; i++ {
				n, err := unix.Read(a.tun, buf)
				if err != nil {
					break
				}
				if n > 0 && buf[0]>>4 == 4 {
					a.out++
					if a.fork {
						a.said[a.out%uint64(len(a.said))] = bytes.Clone(buf[:n])
					}
					a.say(message{'E', a.out, a.in, 0, buf[:n]})
				}
			}
		}
	}
}

func (a *agent) heard(m message, from unix.Sockaddr) {
	switch m.kind {
	case 'D':
		switch {
		case a.shut: // it will be asked for again
		case m.a == a.in+1:
			if _, err := unix.Write(a.tun, m.body); err == unix.EAGAIN {
				return
			}
			a.in++
			atomic.StoreUint64(a.seen, a.in)
		case m.a > a.in+1:
			if t := now(unix.CLOCK_MONOTONIC); a.asked != a.in || t-a.askedAt > int64(2*time.Millisecond) {
				a.asked, a.askedAt = a.in, t
				a.say(message{kind: 'L', a: a.in})
			}
		}
	case 'Q':
		a.peer = from
		a.say(message{'R', a.in, a.out, a.isFork(), a.standing(a.shim.positions())})
	case 'H':
		if !a.fork && !a.shut && m.a <= a.held {
			return // it came twice or late, and the gate has been shut and open since
		}
		if !a.shut {
			a.shut, a.held = true, m.a
			if !a.fork {
				a.still = a.shim.hold()
			}
			a.at, a.turn = a.shim.positions(), atomic.LoadUint64(&a.shim.turn)
			if !a.fork {
				a.host, _ = os.Hostname()
				a.shim.drain(a.say)
			}
			a.shutSince, a.shutTime = now(unix.CLOCK_MONOTONIC), now(unix.CLOCK_REALTIME)
		}
		still := m.a << 1
		if a.still {
			still |= 1
		}
		at := a.at
		if a.fork {
			at = a.shim.positions()
		}
		unix.Sendto(a.udp, message{'S', a.in, a.out, still, a.standing(at)}.encode(a.token), 0, from)
		if !a.fork {
			a.shim.forgive()
		}
	case 'Y':
		if m.a < shimSlots && !a.fork {
			atomic.StoreUint64(&a.shim.slot[m.a].limit, m.b)
			if m.c == 1 {
				a.shim.sent[m.a] = m.b
			}
		}
	case 'W':
		for n := max(m.a, a.out-min(a.out, uint64(len(a.said)))) + 1; a.fork && n <= a.out; n++ {
			a.say(message{'E', n, a.in, 0, a.said[n%uint64(len(a.said))]})
		}
	case 'Z':
		atomic.StoreUint32(&a.shim.letGo, 1)
		unix.Sendto(a.udp, message{kind: 'Z'}.encode(a.token), 0, from)
	case 'T':
		a.rename()
		atomic.StoreUint32(&a.shim.mode, modeOff)
		unix.Sendto(a.udp, message{kind: 'T'}.encode(a.token), 0, from)
	case 'N':
		if a.fork && !a.anew.Load() {
			a.ports = listening(a.server.Pid)
			a.anew.Store(true)
			a.setClock(int64(m.c) - int64(early))
			a.server.Signal(unix.SIGTERM)
			time.AfterFunc(early, func() { a.server.Kill() })
		}
		if a.ready.Load() && now(unix.CLOCK_REALTIME) >= int64(m.c) {
			unix.Sendto(a.udp, message{kind: 'N'}.encode(a.token), 0, from)
		}
	case 'G':
		if a.fork && !a.shut { // it is open: only the answer was lost
			a.say(message{'O', a.in, a.out, 0, nil})
			return
		}
		if a.fork && m.c != 0 {
			a.rename()
			a.setClock(int64(m.c))
			if err := a.shim.load(feedFile); err != nil && !errors.Is(err, os.ErrNotExist) {
				fmt.Println("whodunit: the answers:", err)
			}
		}
		a.open(0)
	}
}

// standing says how many bytes of answers each thread of the server has had, and what it asks for in vain.
func (a *agent) standing(at []uint64) []byte {
	b, _ := json.Marshal(standing{at, a.shim.astray(), atomic.LoadUint32(&a.shim.died)})
	return b
}

// rename gives a fork the name of the machine it was, because a server may read it. virtax gives it a new one.
func (a *agent) rename() {
	if !a.fork || a.host == "" {
		return
	}
	if err := unix.Sethostname([]byte(a.host)); err != nil {
		fmt.Println("whodunit: the machine's name cannot be set:", err)
	}
}

// open opens the gate; late is 1 when no capture came while it was shut.
func (a *agent) open(late uint64) {
	a.shut = false
	if !a.fork {
		atomic.StoreUint32(&a.shim.mode, modeRecord)
	}
	a.say(message{'O', a.in, a.out, late, nil})
	a.say(message{kind: 'L', a: a.in})
}

// wentOn is called when a capture is over, here or in a fork.
func (a *agent) wentOn(carried uint64) {
	if carried != a.carried {
		// A machine started from the point. Nothing may be said until somebody who plays the world is there, and
		// the time is the point's.
		a.carried, a.fork, a.peer = carried, true, nil
		at, turn := a.at, a.turn
		if !a.shut {
			at, turn = a.shim.positions(), a.shim.turn
		}
		a.shim.forked(at, turn)
		if !a.shut {
			a.shut, a.shutSince, a.shutTime = true, now(unix.CLOCK_MONOTONIC), 0
			a.ahead = now(unix.CLOCK_REALTIME) - now(unix.CLOCK_MONOTONIC)
			fmt.Println("whodunit: this snapshot was not taken by whodunit; its place in the recording is not exact")
		} else {
			a.setClock(a.shutTime + now(unix.CLOCK_MONOTONIC) - a.shutSince)
		}
		return
	}
	if a.shut && !a.fork {
		a.open(0)
	}
}

func (a *agent) setClock(t int64) {
	a.ahead = t - now(unix.CLOCK_MONOTONIC)
	ts := unix.NsecToTimespec(t)
	if err := unix.ClockSettime(unix.CLOCK_REALTIME, &ts); err != nil {
		fmt.Println("whodunit: the clock cannot be set:", err)
	}
	rearm(a.clock)
}
