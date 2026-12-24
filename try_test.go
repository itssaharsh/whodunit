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

// What a number of the old build and of the other one says. The old build is the control: when it does not go wrong again, or a copy
// fails, nothing is said about the other one, and it is not even started.
func TestTryBuilds(t *testing.T) {
	v := variable{size: 4, signed: true}
	is := func(bad uint64) func(variable, uint64) (bool, error) {
		return func(_ variable, x uint64) (bool, error) { return x == bad, nil }
	}
	for _, c := range []struct {
		old, other uint64
		fails      string
		want       string
		ran        string
	}{
		{5, 1, "none", "so with new it is not so", " new"},
		{5, 5, "none", "so with new it is the same", " new"},
		{1, 1, "none", "so nothing can be said about new: the old build did not go wrong again", ""},
		{1, 5, "none", "so nothing can be said about new: the old build did not go wrong again", ""},
		{5, 1, "", "nothing can be said about new: the copy with the old build: broken", ""},
		{5, 1, "new", "nothing can be said about new: its copy: broken", " new"},
	} {
		ran := ""
		got, err := tryBuilds("new", is(5), func(build string) (variable, uint64, error) {
			if build != "" {
				ran += " " + build
			}
			if build == c.fails {
				return v, 0, errors.New("broken")
			}
			return v, map[string]uint64{"": c.old, "new": c.other}[build], nil
		})
		if err != nil {
			got += err.Error()
		}
		if got != c.want || ran != c.ran {
			t.Errorf("%+v: %q, ran%q", c, got, ran)
		}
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
