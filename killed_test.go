package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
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

// pretendVx has a server, a fork and a disk of the point pnt_1, a point of that fork with a fork of its own, and things of others. What
// else it is told it writes down in "did".
func pretendVx(t *testing.T, dir string) {
	os.WriteFile(filepath.Join(dir, "vx"), []byte(`#!/bin/sh
case "$*" in
"machine list --json") echo '{"machines":[{"id":"server","name":"base","labels":{}},{"id":"fork","labels":{"whodunit":"pnt_1"}},{"id":"second","labels":{"whodunit":"pnt_f"}},{"id":"other","labels":{"whodunit":"pnt_9"}}]}' ;;
"point list --json") echo '{"points":[{"id":"pnt_1","labels":{"whodunit":"mine"}},{"id":"pnt_f","labels":{"whodunit":"pnt_1"}},{"id":"pnt_9","labels":{"whodunit":"theirs"}}]}' ;;
"disk list --json") echo '{"disks":[{"id":"half","labels":{"whodunit":"pnt_1"}},{"id":"theirs"}]}' ;;
"point list --label whodunit=mine --json") echo '{"points":[{"id":"pnt_1"},{"id":"pnt_2"}]}' ;;
*) echo "$*" >> "${0%/*}/did" ;;
esac
`), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

// The first server still has the shim loaded when a second recording brings its own.
func TestSecondShim(t *testing.T) {
	in, start := withShim(t, `#include <time.h>
#include <unistd.h>
int main(void) { struct timespec t; for (;;) { clock_gettime(CLOCK_REALTIME, &t); usleep(1000); } }`)
	s, c := start(modeRecord)
	time.Sleep(200 * time.Millisecond)
	same, _ := os.ReadFile(in("shim.so"))
	if err := replace(in("shim.so"), same); err != nil {
		t.Fatal(err)
	}
	was := s.positions()
	time.Sleep(200 * time.Millisecond)
	if now := s.positions(); len(was) != 1 || now[0] <= was[0] || c.Process.Signal(syscall.Signal(0)) != nil {
		t.Fatal("the first server stands still or is dead: ", was, now)
	}
}

// machine.sh fails at its last step: what it had made is gone again.
func TestMachineFails(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("no jq here")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "vx"), []byte(`#!/bin/sh
echo "$1 $2 $3" >> "${0%/*}/did"
case "$1 $2" in
"machine exec") exit 1 ;;
*) echo "{\"id\": \"$1\"}" ;;
esac
`), 0o755)
	c := exec.Command("./machine.sh")
	c.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
	out, err := c.Output()
	did, _ := os.ReadFile(filepath.Join(dir, "did"))
	if err == nil || len(out) != 0 || !strings.HasSuffix(string(did), "machine exec machine\nmachine stop machine\nmachine remove machine\nnetwork remove network\n") {
		t.Fatalf("%v, it printed %q and did\n%s", err, out, did)
	}
}

// A terminal that is closed ends a question, and its forks go with it.
func TestHangup(t *testing.T) {
	if os.Getenv("HANGUP") != "" {
		sweepWhenStopped([]place{{stop: stop{ID: "pnt_1"}}})
		os.Stdout.WriteString("ready\n")
		time.Sleep(20 * time.Second)
		return
	}
	if signal.Ignored(syscall.SIGHUP) {
		t.Skip("run with nohup")
	}
	dir := t.TempDir()
	pretendVx(t, dir)
	c := exec.Command(os.Args[0], "-test.run=^TestHangup$")
	c.Env = append(os.Environ(), "HANGUP=yes")
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	out.Read(make([]byte, 6))
	c.Process.Signal(syscall.SIGHUP)
	c.Wait()
	did, _ := os.ReadFile(filepath.Join(dir, "did"))
	if want := "machine stop fork --force --wait\nmachine remove fork --disks boot\nmachine stop second --force --wait\nmachine remove second --disks boot\ndisk remove half\npoint remove pnt_f\n"; string(did) != want {
		t.Errorf("it did %q, not %q", did, want)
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
	pretendVx(t, dir)
	if err := forgetMain([]string{"-dir", rec.dir}); err != nil {
		t.Fatal(err)
	}
	did, _ := os.ReadFile(filepath.Join(dir, "did"))
	want := []string{"machine stop fork --force --wait", "machine remove fork --disks boot", "machine stop second --force --wait", "machine remove second --disks boot", "disk remove half", "point remove pnt_f", "point remove pnt_1", "point remove pnt_2"}
	if got := strings.Split(strings.TrimSpace(string(did)), "\n"); !slices.Equal(got, want) {
		t.Errorf("forget did %q, not %q", got, want)
	}
	if _, err := os.Stat(rec.dir); err == nil {
		t.Error("the recording is still there")
	}
}
