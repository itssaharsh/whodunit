package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// What the numbers of the old build and of the other one say. The old build is the control: when it does not go wrong again, when a copy
// fails, or when the runs do not agree, nothing is said about the other one.
func TestTryBuilds(t *testing.T) {
	for _, c := range []struct{ old, other, want, ran string }{ // one letter for each run: x is the wrong number, e a copy that fails
		{"xxx", "...", "so with new it is not so", "ononon"},
		{"xxx", "xxx", "so with new it is the same", "ononon"},
		{".", "", "so nothing can be said about new: the old build did not go wrong again", "o"},
		{"xx.", "..", "so nothing can be said about new: the old build did not go wrong again", "onono"},
		{"xx", ".x", "so nothing can be said about new: it went wrong in 1 of 2 runs", "onon"},
		{"xxx", "xx.", "so nothing can be said about new: it went wrong in 2 of 3 runs", "ononon"},
		{"e", "", "nothing can be said about new: the copy with the old build: broken", "o"},
		{"x", "e", "nothing can be said about new: its copy: broken", "on"},
	} {
		ran := ""
		got, err := tryBuilds("new", 3, func(_ variable, x uint64) (bool, error) { return x == 'x', nil }, func(build string) (variable, uint64, error) {
			who, left := "o", &c.old
			if build != "" {
				who, left = "n", &c.other
			}
			ran += who
			now := (*left)[0]
			if *left = (*left)[1:]; now == 'e' {
				return variable{}, 0, errors.New("broken")
			}
			return variable{size: 1}, uint64(now), nil
		})
		if err != nil {
			got += err.Error()
		}
		if got != c.want || ran != c.ran {
			t.Errorf("%q after %q, not %q after %q", got, ran, c.want, c.ran)
		}
	}
}

// When the gate of a copy is shut, the agent keeps how far the server's threads are: a copy of that copy begins there.
func TestCopyOfCopy(t *testing.T) {
	a := &agent{udp: -1, fork: true, at: []uint64{3}, turn: 1, shim: &shim{shimShared: &shimShared{used: 1, turn: 5}}}
	a.shim.slot[0].pos = 9
	a.heard(message{kind: 'H'}, &unix.SockaddrInet4{})
	if len(a.at) != 1 || a.at[0] != 9 || a.turn != 5 {
		t.Fatal(a.at, a.turn)
	}
}

// In a copy, and only there, the agent ends the server once and starts its command again: with the file that is there by then, and
// without the shim. It answers when the new server waits for clients and the snapshot's time has come.
func TestStartAnew(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("it would set this computer's clock")
	}
	was := pidFile
	defer func() { pidFile = was }()
	pidFile = filepath.Join(t.TempDir(), "pid")
	server, out := pidFile+".sh", pidFile+".out"
	build := func(name string) {
		if err := replace(server, []byte("#!/bin/sh\necho "+name+" shim=${LD_PRELOAD##*/} >> "+out+"\nexec sleep 100\n")); err != nil {
			t.Fatal(err)
		}
	}
	said := func() string { b, _ := os.ReadFile(out); return string(b) }
	pid := func() string { b, _ := os.ReadFile(pidFile); return string(b) }
	build("old")
	a, started := &agent{udp: -1, shim: &shim{shimShared: &shimShared{}}, ended: make(chan error, 1)}, make(chan error)
	go a.run([]string{server}, started)
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	defer func() { a.server.Kill() }()
	time.Sleep(300 * time.Millisecond)
	first := pid()
	build("new")
	tell := func() {
		a.heard(message{kind: 'N', c: uint64(now(unix.CLOCK_REALTIME))}, &unix.SockaddrInet4{})
		time.Sleep(500 * time.Millisecond)
	}
	if tell(); pid() != first || said() != "old shim=whodunit-shim.so\n" {
		t.Fatalf("a server that is no copy was ended: %q", said())
	}
	a.fork = true
	for range 2 { // asked again until it answers
		tell()
	}
	if want := "old shim=whodunit-shim.so\nnew shim=\n"; pid() == first || said() != want || !a.ready.Load() {
		t.Fatalf("%q was started, not %q; ready: %v", said(), want, a.ready.Load())
	}
	second, _ := strconv.Atoi(strings.TrimSpace(pid()))
	unix.Kill(second, unix.SIGKILL)
	if err := <-a.ended; err == nil {
		t.Error("the end of the second server is not the end")
	}
}
