package main

import (
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

const (
	runDir      = "/run/whodunit"
	pidFile     = runDir + "/pid"
	lastFile    = runDir + "/last"
	carriedFile = "/sys/kernel/virtax/restored" // virtax: how often this memory was carried into a new machine
	holdAtMost  = 3 * time.Second
)

// An agent stands between the server and everybody else, inside the machine. It counts what it lets in and out, and
// the counts live in its memory: so a point of the machine knows by itself which packet comes next.
type agent struct {
	token     []byte
	tun, udp  int
	clock     int
	in, out   uint64
	seen      *uint64 // in, where a debugger's script can read it
	peer      unix.Sockaddr
	shut      bool
	shutSince int64 // on the monotonic clock
	shutTime  int64 // on the wall clock
	fork      bool
	carried   string
	asked     uint64 // the last gap told, and when
	askedAt   int64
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
	a := &agent{token: token, carried: carriedNow()}
	if a.seen, err = shared(lastFile); err != nil {
		return err
	}
	if a.udp, err = udpSocket(agentPort); err != nil {
		return err
	}
	if a.clock, err = clockWatch(); err != nil {
		return err
	}
	ended := make(chan error, 1)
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
		cmd := exec.Command(command[0], command[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			started <- err
			return
		}
		started <- os.WriteFile(pidFile, []byte(fmt.Sprintln(cmd.Process.Pid)), 0o644)
		ended <- cmd.Wait()
	}()
	if err := <-started; err != nil {
		return err
	}
	fmt.Println("whodunit: the server runs:", strings.Join(command, " "))
	go func() {
		err := <-ended
		fmt.Println("whodunit: the server ended:", err)
		os.Exit(1)
	}()
	runtime.LockOSThread()
	return a.serve()
}

func carriedNow() string {
	b, err := os.ReadFile(carriedFile)
	if err != nil {
		return ""
	}
	return string(b)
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
		if _, err := unix.Poll(fds, 500); err != nil && err != unix.EINTR {
			return err
		}
		// The clock first: it is how the agent learns that it now runs in another machine.
		if fds[1].Revents != 0 {
			a.clockSet()
		}
		if a.shut && !a.fork && now(unix.CLOCK_MONOTONIC)-a.shutSince > int64(holdAtMost) {
			fmt.Println("whodunit: no capture came; the gate opens again")
			a.open()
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
		a.say(message{'R', a.in, a.out, a.isFork(), nil})
	case 'H':
		if !a.shut {
			a.shut, a.shutSince, a.shutTime = true, now(unix.CLOCK_MONOTONIC), now(unix.CLOCK_REALTIME)
		}
		unix.Sendto(a.udp, message{'S', a.in, a.out, 0, nil}.encode(a.token), 0, from)
	case 'G':
		if a.fork && m.c != 0 {
			a.setClock(int64(m.c))
		}
		a.open()
	}
}

func (a *agent) open() {
	a.shut = false
	a.say(message{kind: 'O', a: a.in, b: a.out})
	a.say(message{kind: 'L', a: a.in})
}

// clockSet is called when the clock was set: the capture is over, here or in a fork.
func (a *agent) clockSet() {
	rearm(a.clock)
	if c := carriedNow(); c != a.carried {
		// A machine started from the point. Nothing may be said until somebody who plays the world is there, and
		// the time is the point's.
		a.carried, a.fork, a.peer = c, true, nil
		if !a.shut {
			a.shut, a.shutSince, a.shutTime = true, now(unix.CLOCK_MONOTONIC), 0
			fmt.Println("whodunit: this point was not taken by whodunit; its place in the recording is not exact")
		} else {
			a.setClock(a.shutTime + now(unix.CLOCK_MONOTONIC) - a.shutSince)
		}
		return
	}
	if a.shut && !a.fork {
		a.open()
	}
}

func (a *agent) setClock(t int64) {
	ts := unix.NsecToTimespec(t)
	if err := unix.ClockSettime(unix.CLOCK_REALTIME, &ts); err != nil {
		fmt.Println("whodunit: the clock cannot be set:", err)
	}
	rearm(a.clock)
}
