package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A server whose threads are frozen for a point must go on when the agent that froze it is killed.
func TestAgentGone(t *testing.T) {
	dir := t.TempDir()
	in := func(name string) string { return filepath.Join(dir, name) }
	// It ends at once if the shim did not have the heap made before main, and with it glibc's random key.
	os.WriteFile(in("server.c"), []byte(`#include <malloc.h>
#include <time.h>
#include <unistd.h>
int main(void) { struct timespec t; if (!mallinfo2().arena) return 1; for (;;) { clock_gettime(CLOCK_MONOTONIC, &t); usleep(1000); if (write(1, ".", 1) < 0) return 1; } }`), 0o600)
	for _, args := range [][]string{
		{"-o", in("server"), in("server.c")},
		{"-shared", "-fPIC", "-O2", "-ffreestanding", "-fno-stack-protector", "-fno-builtin", "-fvisibility=hidden", "-nostdlib", `-DAREA="` + in("area") + `"`, "-o", in("shim.so"), "shim/shim.c"},
	} {
		if out, err := exec.Command("gcc", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	s, err := openShim(in("area"))
	if err != nil {
		t.Fatal(err)
	}
	s.magic, s.mode = shimMagic, modeFreeze
	agent := exec.Command("sh", "-c", `LD_PRELOAD="$0/shim.so" "$0/server" > "$0/out" & wait`, dir)
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	s.agent = uint32(agent.Process.Pid)
	defer func() { // the server is nobody's child in the end
		if p, err := os.FindProcess(int(s.owner)); err == nil && s.owner != 0 {
			p.Kill()
		}
	}()
	said := func() int64 {
		f, err := os.Stat(in("out"))
		if err != nil {
			return 0
		}
		return f.Size()
	}
	time.Sleep(300 * time.Millisecond)
	if s.owner == 0 || said() != 0 || atomic.LoadUint32(&s.mode) != modeFreeze {
		t.Fatalf("the server (%d) is not frozen: %d bytes, mode %d", s.owner, said(), s.mode)
	}
	agent.Process.Kill()
	agent.Wait()
	for end := time.Now().Add(3 * time.Second); said() == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the agent is gone and the server stands still, or had no heap")
		}
	}
}

// forget takes with it what killed programs left, and nothing of anybody else's.
func TestForgetTakesAll(t *testing.T) {
	dir := t.TempDir()
	rec := recording{ID: "mine", dir: filepath.Join(dir, "recording")}
	if err := rec.save(); err != nil {
		t.Fatal(err)
	}
	f, _ := os.Create(rec.part(1))
	body, _ := json.Marshal(stop{ID: "pnt_1"})
	entry{'P', 1, 0, 0, body}.write(f)
	f.Close()
	os.WriteFile(filepath.Join(dir, "vx"), []byte(`#!/bin/sh
case "$*" in
"machine list --json") echo '{"machines":[{"id":"server","name":"base","labels":{}},{"id":"fork","labels":{"whodunit":"pnt_1"}},{"id":"other","labels":{"whodunit":"pnt_9"}}]}' ;;
"disk list --json") echo '{"disks":[{"id":"half","labels":{"whodunit":"pnt_1"}},{"id":"theirs"}]}' ;;
"point list --label whodunit=mine --json") echo '{"points":[{"id":"pnt_1"},{"id":"pnt_2"}]}' ;;
*) echo "$*" >> "${0%/*}/did" ;;
esac
`), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := forgetMain([]string{"-dir", rec.dir}); err != nil {
		t.Fatal(err)
	}
	did, _ := os.ReadFile(filepath.Join(dir, "did"))
	want := []string{"machine stop fork --force --wait", "machine remove fork --disks boot", "disk remove half", "point remove pnt_1", "point remove pnt_2"}
	if got := strings.Split(strings.TrimSpace(string(did)), "\n"); !slices.Equal(got, want) {
		t.Errorf("forget did %q, not %q", got, want)
	}
	if _, err := os.Stat(rec.dir); err == nil {
		t.Error("the recording is still there")
	}
}
