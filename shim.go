package main

import (
	"debug/elf"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The shim is a small library loaded into the server. It writes down what the server learns from the clock and from
// its system calls, and gives a fork the same answers again. shim/shim.c says how.
//
//go:embed shim/shim.so
var shimLibrary []byte

const (
	shimFile = "/usr/local/lib/whodunit-shim.so"
	shimArea = runDir + "/shim"

	modeOff    = 0
	modeRecord = 1
	modeHold   = 2
	modeReplay = 3
	modeFreeze = 4

	shimMagic = 0x57484f31
	shimSlots = 63
	shimRing  = 1 << 20
	shimHead  = 4096
	shimNote  = 8192 // two for each thread, after the rings; only forks fill them
	shimStack = 1 << 16

	parkAtMost = 20 * time.Millisecond // before a point is taken anyway, and marked as one that cannot end a replay
	chunk      = 1200                  // of answers in one message
)

// These two mirror shim/shim.c.
type shimSlot struct {
	pos, limit              uint64
	tid, parked, lost, asks uint32
	frame, cpu, out, size   uint64
}

type shimShared struct {
	magic, mode, used, owner uint32
	turn, stacks             uint64
	died, letGo, agent       uint32
	_                        [5]uint32
	slot                     [shimSlots]shimSlot
}

type shim struct {
	*shimShared
	all  []byte
	sent [shimSlots]uint64 // how far the recorder has been told
	feed map[int][]byte    // in a fork: the answers to come
}

// replace puts a new file in the place of an old one. A server that has the old one loaded keeps it; if it were written over, that
// server would crash.
func replace(path string, content []byte) error {
	if err := os.WriteFile(path+".new", content, 0o755); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

func makeShim() (*shim, error) {
	if err := replace(shimFile, shimLibrary); err != nil {
		return nil, err
	}
	os.Remove(shimArea)
	s, err := openShim(shimArea)
	if err != nil {
		return nil, err
	}
	s.magic, s.mode, s.agent = shimMagic, modeRecord, uint32(os.Getpid())
	return s, nil
}

func openShim(path string) (*shim, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	size := shimHead + shimSlots*(shimRing+2*shimNote)
	if err := f.Truncate(int64(size)); err != nil {
		return nil, err
	}
	b, err := unix.Mmap(int(f.Fd()), 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	return &shim{shimShared: (*shimShared)(unsafe.Pointer(&b[0])), all: b}, nil
}

func (s *shim) threads() int { return min(int(atomic.LoadUint32(&s.used)), shimSlots) }

func (s *shim) positions() (all []uint64) {
	for i := range s.threads() {
		all = append(all, atomic.LoadUint64(&s.slot[i].pos))
	}
	return all
}

// piece copies answers out of a thread's ring.
func (s *shim) piece(slot int, from, to uint64) []byte {
	ring := s.all[shimHead+slot*shimRing:][:shimRing]
	b := make([]byte, 0, to-from)
	for from < to {
		o := from % shimRing
		n := min(to-from, shimRing-o)
		b = append(b, ring[o:o+n]...)
		from += n
	}
	return b
}

// drain tells the recorder the answers it has not been told.
func (s *shim) drain(say func(message)) {
	for i := range s.threads() {
		for end := atomic.LoadUint64(&s.slot[i].pos); s.sent[i] < end; {
			to := min(end, s.sent[i]+chunk)
			say(message{'X', uint64(i), s.sent[i], 0, s.piece(i, s.sent[i], to)})
			s.sent[i] = to
		}
	}
}

// hold makes every thread of the server wait at its next question to the outside, and says whether all of them do.
// Threads that come back from a call go on to the next one; only when none has, they are frozen where they are.
func (s *shim) hold() bool {
	for end := time.Now().Add(parkAtMost); ; {
		atomic.StoreUint32(&s.mode, modeHold)
		still, at := s.quiet(), s.positions()
		atomic.StoreUint32(&s.mode, modeFreeze)
		still = s.quiet() && still
		if same := slices.Equal(at, s.positions()); same || time.Now().After(end) {
			return still && same
		}
	}
}

func (s *shim) quiet() bool {
	for end := time.Now().Add(parkAtMost); time.Now().Before(end); time.Sleep(20 * time.Microsecond) {
		all := true
		for i := range s.threads() {
			all = all && asleep(s.owner, s.slot[i].tid)
		}
		if all {
			return true
		}
	}
	return false
}

// asleep is true for a thread that waits, or is gone.
func asleep(pid, tid uint32) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/task/%d/stat", pid, tid))
	if err != nil {
		return true
	}
	_, after, _ := strings.Cut(string(b), ") ")
	return strings.HasPrefix(after, "S")
}

// forked turns the shim around: from here on the answers come from the recording, from the point's positions on.
func (s *shim) forked(at []uint64, turn uint64) {
	s.quiet()
	for i := range s.slot {
		if i < len(at) {
			atomic.StoreUint64(&s.slot[i].pos, at[i])
		}
		s.slot[i].limit, s.slot[i].asks = s.slot[i].pos, 0
	}
	s.turn = turn
	s.feed = map[int][]byte{}
	atomic.StoreUint32(&s.mode, modeReplay)
}

// give adds answers to a thread's future; they must follow what it has.
func (s *shim) give(slot int, from uint64, b []byte) error {
	if slot >= shimSlots || from != s.slot[slot].limit+uint64(len(s.feed[slot])) {
		return fmt.Errorf("answers of thread %d from %d do not follow", slot, from)
	}
	s.feed[slot] = append(s.feed[slot], b...)
	return nil
}

// top fills the rings as far as they have room, and says whether there is more to come.
func (s *shim) top() (more bool) {
	for i, b := range s.feed {
		slot := &s.slot[i]
		limit := slot.limit
		n := min(uint64(len(b)), atomic.LoadUint64(&slot.pos)+shimRing-limit)
		ring := s.all[shimHead+i*shimRing:][:shimRing]
		for k := uint64(0); k < n; {
			k += uint64(copy(ring[(limit+k)%shimRing:], b[k:n]))
		}
		atomic.StoreUint64(&slot.limit, limit+n)
		s.feed[i] = b[n:]
		more = more || len(b[n:]) > 0
	}
	return more
}

// missed are calls that tell a server about the outside, or order its threads, and that the shim does not write down.
var missed = strings.Fields(`select pselect ppoll __ppoll_chk epoll_pwait2 recvfrom __recvfrom_chk recvmsg recvmmsg readv preadv
	preadv2 signalfd aio_read getaddrinfo times sysinfo pthread_mutex_timedlock pthread_mutex_clocklock pthread_rwlock_rdlock
	pthread_rwlock_wrlock pthread_spin_lock sem_wait sem_timedwait pthread_barrier_wait io_uring_queue_init
	arc4random arc4random_buf arc4random_uniform`)

// missedBy says which of them a running program can call: it reads what the program and its libraries ask of others.
func missedBy(pid int) (all []string) {
	maps, _ := os.ReadFile(fmt.Sprintf("/proc/%d/maps", pid))
	read := map[string]bool{}
	for line := range strings.Lines(string(maps)) {
		f := strings.Fields(line)
		if len(f) < 6 || read[f[5]] || f[5] == shimFile || strings.Contains(f[5], "/libc.so") || strings.Contains(f[5], "/ld-linux") {
			continue
		}
		read[f[5]] = true
		if e, err := elf.Open(f[5]); err == nil {
			symbols, _ := e.ImportedSymbols()
			for _, s := range symbols {
				if slices.Contains(missed, s.Name) && !slices.Contains(all, s.Name) {
					all = append(all, s.Name)
				}
			}
			e.Close()
		}
	}
	return all
}

// A standing is where the server's threads are in the recording's answers.
type standing struct {
	At     []uint64 `json:"at"`
	Astray string   `json:"astray,omitempty"`
	Died   uint32   `json:"died,omitempty"` // the signal it dies of; it stands where it failed
}

var questions = map[uint32]string{'c': "the clock", 'e': "what is ready (epoll)", 'p': "what is ready (poll)", 'r': "bytes of a socket",
	'f': "bytes of a file", 'w': "a write", 'a': "a new connection", 'x': "random numbers", 'u': "its use of the processor", 's': "sleep", 't': "a wait for another thread", 'n': "to wake another thread", 'l': "a mutex", 'y': "a mutex if it is free"}

// astray says what a fork's server asked for where the real server had asked for something else.
func (s *shim) astray() string {
	for i := range s.threads() {
		if q := atomic.LoadUint32(&s.slot[i].asks); q != 0 {
			return fmt.Sprintf("thread %d asked for %s", i, questions[q])
		}
		if s.slot[i].lost != 0 {
			return "answers were lost"
		}
	}
	return ""
}

// load reads the answers a replayer has put in the fork.
func (s *shim) load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var bad error
	err = readLog(f, func(x entry) {
		if err := s.give(int(x.n), x.e, x.body); err != nil && bad == nil {
			bad = err
		}
	})
	return errors.Join(err, bad)
}

// forgive forgets lost answers once they are told: what is recorded after this point is whole again.
func (s *shim) forgive() {
	for i := range s.threads() {
		atomic.StoreUint32(&s.slot[i].lost, 0)
	}
}
