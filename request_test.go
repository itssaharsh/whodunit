package main

import (
	"debug/elf"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A server with a loop that the compiler makes one function of. W writes the number while the request is worked on, T has a timer of
// the loop write it a moment later, H has another thread write it, and B has both threads write it at the same moments.
const requestServer = `#include <arpa/inet.h>
#include <pthread.h>
#include <stdlib.h>
#include <sys/epoll.h>
#include <sys/prctl.h>
#include <time.h>
#include <unistd.h>
int wrong;
static int due, handed;
static pthread_mutex_t mutex = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t cond = PTHREAD_COND_INITIALIZER;
static volatile int here, there;
__attribute__((noinline)) static void even(int i) { wrong = 100 + 2 * i; }
__attribute__((noinline)) static void odd(int i) { wrong = 101 + 2 * i; }
static void both(volatile int *me, volatile int *you, void (*write)(int)) {
  for (int i = 1; i <= 20; i++) {
    *me = i;
    while (*you < i);
    write(i);
  }
}
static void *work(void *x) {
  for (;;) {
    pthread_mutex_lock(&mutex);
    while (!handed) pthread_cond_wait(&cond, &mutex);
    int n = handed;
    handed = 0;
    if (n > 0) wrong = n;
    pthread_mutex_unlock(&mutex);
    if (n < 0) both(&there, &here, odd);
  }
}
static void handle(const char *b) {
  if (b[0] == 'W') wrong = atoi(b + 1);
  if (b[0] == 'T') due = atoi(b + 1);
  if (b[0] == 'H' || b[0] == 'B') {
    pthread_mutex_lock(&mutex);
    handed = atoi(b + 1);
    pthread_cond_signal(&cond);
    pthread_mutex_unlock(&mutex);
  }
  if (b[0] == 'B') both(&here, &there, even);
}
static void serve(int e, int fd) {
  char b[64];
  ssize_t n = read(fd, b, sizeof b - 1);
  if (n <= 0) { close(fd); return; }
  b[n] = 0;
  handle(b);
  if (write(fd, "+", 1) != 1) exit(1);
}
static void timer(void) { if (due) wrong = due, due = 0; }
int main(int argc, char **argv) {
  struct sockaddr_in at = {.sin_family = AF_INET, .sin_port = htons(atoi(argv[1])), .sin_addr.s_addr = htonl(INADDR_LOOPBACK)};
  int l = socket(AF_INET, SOCK_STREAM, 0), e = epoll_create1(0), one = 1;
  struct epoll_event ev = {.events = EPOLLIN, .data.fd = l}, got[64];
  struct timespec now;
  pthread_t t;
  prctl(PR_SET_PTRACER, PR_SET_PTRACER_ANY);
  setsockopt(l, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one);
  if (bind(l, (void *)&at, sizeof at) || listen(l, 64)) return 1;
  clock_gettime(CLOCK_MONOTONIC, &now);
  pthread_create(&t, 0, work, 0);
  epoll_ctl(e, EPOLL_CTL_ADD, l, &ev);
  for (;;) {
    int n = epoll_wait(e, got, 64, -1);
    for (int i = 0; i < n; i++) {
      if (got[i].data.fd != l) { serve(e, got[i].data.fd); continue; }
      ev.data.fd = accept(l, 0, 0);
      epoll_ctl(e, EPOLL_CTL_ADD, ev.data.fd, &ev);
    }
    timer();
  }
}`

// withShim builds a program and the shim. The program starts with the shim and an area of its own each time.
func withShim(t *testing.T, source string) (in func(string) string, start func(mode uint32, args ...string) (*shim, *exec.Cmd)) {
	dir := t.TempDir()
	in = func(name string) string { return filepath.Join(dir, name) }
	os.WriteFile(in("server.c"), []byte(source), 0o600)
	for _, args := range [][]string{
		{"-g", "-O2", "-no-pie", "-pthread", "-o", in("server"), in("server.c")},
		{"-shared", "-fPIC", "-O2", "-ffreestanding", "-fno-stack-protector", "-fno-builtin", "-fvisibility=hidden", "-nostdlib", `-DAREA="` + in("area") + `"`, "-o", in("shim.so"), "shim/shim.c"},
	} {
		if out, err := exec.Command("gcc", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	return in, func(mode uint32, args ...string) (*shim, *exec.Cmd) {
		os.Remove(in("area"))
		s, err := openShim(in("area"))
		if err != nil {
			t.Fatal(err)
		}
		s.magic, s.mode, s.agent = shimMagic, mode, uint32(os.Getpid())
		c := exec.Command(in("server"), args...)
		c.Env = append(os.Environ(), "LD_PRELOAD="+in("shim.so"))
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Process.Kill(); c.Wait() })
		return s, c
	}
}

// again puts the answers that one run had in front of another run of the same program.
func (s *shim) again(t *testing.T, was *shim) {
	for i, end := range was.positions() {
		if end > shimRing {
			t.Fatal("too much was said")
		}
		copy(s.all[shimHead+i*shimRing:], was.piece(i, 0, end))
		s.slot[i].limit = end
	}
}

// One thread wakes another through a pipe and through an eventfd. The one that is woken can write its answer down before the
// one that woke it does, and a copy must get over that.
func TestPipe(t *testing.T) {
	_, start := withShim(t, `#include <pthread.h>
#include <stdint.h>
#include <stdlib.h>
#include <sys/epoll.h>
#include <sys/eventfd.h>
#include <unistd.h>
enum { ROUNDS = 5000 };
static int ends[2], event;
static void *work(void *x) {
  struct epoll_event a = {.events = EPOLLIN, .data.fd = ends[0]}, b = {.events = EPOLLIN, .data.fd = event}, got[2];
  int e = epoll_create1(0);
  epoll_ctl(e, EPOLL_CTL_ADD, ends[0], &a);
  epoll_ctl(e, EPOLL_CTL_ADD, event, &b);
  for (uint64_t bytes = 0, sum = 0, v; bytes < ROUNDS || sum < ROUNDS;) {
    char c;
    for (int n = epoll_wait(e, got, 2, -1), i = 0; i < n; i++)
      if (got[i].data.fd != event) bytes += read(ends[0], &c, 1);
      else if (read(event, &v, 8) == 8) sum += v;
  }
  return 0;
}
int main(void) {
  pthread_t t;
  uint64_t one = 1;
  if (pipe(ends) || (event = eventfd(0, 0)) < 0) return 1;
  pthread_create(&t, 0, work, 0);
  for (int i = 0; i < ROUNDS; i++)
    if (write(ends[1], "x", 1) != 1 || write(event, &one, 8) != 8) return 1;
  pthread_join(t, 0);
  return 0;
}`)
	was, c := start(modeRecord)
	if err := c.Wait(); err != nil {
		t.Fatal(err)
	}
	s, c := start(modeFreeze)
	time.Sleep(100 * time.Millisecond)
	s.again(t, was)
	atomic.StoreUint32(&s.mode, modeReplay)
	ended := make(chan error, 1)
	go func() { ended <- c.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it stands at ", s.positions(), " of ", was.positions(), ": ", s.astray())
	}
}

// Twenty clients ask at the same time. Then the same server gets the same answers again under the debugger, as in a fork, and
// each write must be put down to the client whose request it was, or to nobody.
func TestRequest(t *testing.T) {
	if _, err := exec.LookPath("gdb"); err != nil {
		t.Skip("no gdb here")
	}
	in, start := withShim(t, requestServer)
	os.WriteFile(in("watch.py"), []byte(watchScript), 0o600)
	os.WriteFile(in("seen"), make([]byte, 8), 0o600)
	const clients, requests = 20, 30
	special := map[int]string{7: "W41", 11: "T42", 15: "H43", 19: "B-1"} // client 7 says its word first, and 19 last
	// Each client has an address of its own. They connect one by one, so each gets the same descriptor again.
	talk := func(port string) {
		var all []net.Conn
		for i := range clients {
			var c net.Conn
			var err error
			for range 100 {
				d := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, byte(10+i))}}
				if c, err = d.Dial("tcp", "127.0.0.1:"+port); err == nil {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, c)
		}
		var wait sync.WaitGroup
		for i, c := range all {
			wait.Go(func() {
				for n := range requests {
					say := fmt.Sprintf("noise %d", n)
					if n == i+5 && special[i] != "" {
						say = special[i]
					}
					io.WriteString(c, say)
					time.Sleep(4 * time.Millisecond) // so that the special ones are far enough from each other, in the midst of the noise
					c.SetReadDeadline(time.Now().Add(20 * time.Second))
					if _, err := io.ReadFull(c, make([]byte, 1)); err != nil {
						t.Errorf("client %d: %v", i, err)
						return
					}
				}
			})
		}
		wait.Wait()
		time.Sleep(200 * time.Millisecond) // the other thread, and the server back in its wait
	}

	was, c := start(modeRecord, "17377")
	talk("17377")
	c.Process.Kill()
	s, c := start(modeFreeze, "17378")
	time.Sleep(200 * time.Millisecond)
	s.again(t, was)

	program, err := elf.Open(in("server"))
	if err != nil {
		t.Fatal(err)
	}
	v := variable{size: 4}
	symbols, _ := program.Symbols()
	for _, x := range symbols {
		if x.Name == "wrong" {
			v.at = x.Value
		}
	}
	os.WriteFile(in("watch.gdb"), []byte(v.commands(test{expression: v.place(false)}, in("watch.py"), in("area"), in("seen"))), 0o600)
	log, _ := os.Create(in("watch.log"))
	debugger := exec.Command("gdb", "-p", fmt.Sprint(c.Process.Pid), "-batch", "-x", in("watch.gdb"))
	debugger.Stdout, debugger.Stderr = log, log
	if err := debugger.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { debugger.Process.Kill(); debugger.Wait() }()
	said := func() string { b, _ := os.ReadFile(in("watch.log")); return string(b) }
	for end := time.Now().Add(30 * time.Second); !strings.Contains(said(), "READY"); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the debugger does not get ready:\n", said())
		}
	}
	atomic.StoreUint32(&s.mode, modeReplay)
	talk("17378")
	if s.astray() != "" {
		t.Fatal("the server left the recording: ", s.astray())
	}

	want := map[uint64]string{41: "\"W41\" from 127.0.0.17:", 42: "", 43: ""}
	all := parseWrites(said())
	if len(all) < len(want)+20 {
		t.Fatalf("%d writes:\n%s", len(all), said())
	}
	for i, w := range all {
		if i >= len(want) { // by both threads: either the value and the function belong together, or it says that this is not known
			if by := map[uint64]string{0: "even ", 1: "odd "}[w.value%2]; w.value < 100 || !w.both && !strings.HasPrefix(w.line(), by) {
				t.Errorf("%d was written by %s", w.value, w.line())
			}
			continue
		}
		got := ""
		if w.input != nil {
			got = w.input.words(nil, 0)
		}
		t.Log(w.value, w.line(), got, w.why)
		if expect := want[w.value]; !strings.HasPrefix(got, expect) || (got == "") != (expect == "") || (got == "") != (w.why != "") || w.both {
			t.Errorf("%d was written for %q (%s), not for %q\n%s", w.value, got, w.why, expect, said())
		}
	}
}
