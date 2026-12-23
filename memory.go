package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

const page = 4096

// A region is one writable mapping of a server's process.
type region struct {
	From, To uint64
	Name     string
}

// A span is a part of the memory that is left out of a comparison, for a reason known before anything is compared.
type span struct {
	From, To uint64
	Why      string
}

const (
	deadStack  = "below the end of a thread's stack, where no program may read"
	processor  = "where the kernel writes which processor a thread runs on (rseq)"
	ownStack   = "on the stacks of whodunit's shim, which are not the server's"
	nextAnswer = "what the kernel had already put down for a call that had not come back: it belongs after the point"
)

// layout lists the server's writable regions, and what to leave out of them.
func layout() (all []region, left []span, err error) {
	b, err := os.ReadFile(pidFile)
	if err != nil {
		return nil, nil, err
	}
	proc := "/proc/" + strings.TrimSpace(string(b))
	s, err := openShim(os.O_RDWR)
	if err != nil {
		return nil, nil, err
	}
	// Where each thread's stack ends: at its call into the shim if it stands there, else at its stack pointer.
	var ends []uint64
	inShim := map[string]bool{}
	left = append(left, span{s.stacks, s.stacks + shimSlots*shimStack, ownStack})
	for i := range s.threads() {
		t := &s.slot[i]
		if t.parked == 1 {
			ends = append(ends, t.frame)
			inShim[fmt.Sprint(t.tid)] = true
		}
		if t.cpu != 0 {
			left = append(left, span{t.cpu, t.cpu + 32, processor})
		}
		if t.size != 0 {
			left = append(left, span{t.out, t.out + t.size, nextAnswer})
		}
	}
	threads, _ := os.ReadDir(proc + "/task")
	for _, t := range threads {
		b, _ := os.ReadFile(proc + "/task/" + t.Name() + "/syscall")
		if f := strings.Fields(string(b)); len(f) > 2 && !inShim[t.Name()] {
			sp, _ := strconv.ParseUint(f[len(f)-2], 0, 64)
			ends = append(ends, sp-128) // the ABI lets a function use 128 bytes below its stack pointer
		}
	}
	maps, err := os.ReadFile(proc + "/maps")
	if err != nil {
		return nil, nil, err
	}
	for _, line := range strings.Split(string(maps), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || f[1][1] != 'w' || (len(f) > 5 && strings.Contains(f[5], "/whodunit")) {
			continue
		}
		var r region
		fmt.Sscanf(f[0], "%x-%x", &r.From, &r.To)
		if len(f) > 5 {
			r.Name = f[5]
		}
		for _, end := range ends {
			if end >= r.From && end < r.To {
				left = append(left, span{r.From, end, deadStack})
			}
		}
		all = append(all, r)
	}
	return all, left, nil
}

// memoryMain runs inside a machine: it writes the server's writable memory to standard output. First a line that
// says how it is laid out, then for each region the number of its pages that exist, then each page's address and content.
func memoryMain([]string) error {
	var im image
	var err error
	im.Regions, im.Left, err = layout()
	if err != nil {
		return err
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	if err := json.NewEncoder(out).Encode(im); err != nil {
		return err
	}
	pid, err := os.ReadFile(pidFile)
	if err != nil {
		return err
	}
	proc := "/proc/" + strings.TrimSpace(string(pid))
	mem, err := os.Open(proc + "/mem")
	if err != nil {
		return err
	}
	pagemap, err := os.Open(proc + "/pagemap")
	if err != nil {
		return err
	}
	for _, r := range im.Regions {
		there := make([]byte, (r.To-r.From)/page*8)
		if _, err := pagemap.ReadAt(there, int64(r.From/page*8)); err != nil && err != io.EOF {
			return err
		}
		var pages []uint64
		for i := uint64(0); i < (r.To-r.From)/page; i++ {
			// Bit 63: in memory, 62: in swap. An untouched page of a file has the file's content, so it is read too.
			if binary.LittleEndian.Uint64(there[i*8:])>>62 != 0 || strings.HasPrefix(r.Name, "/") {
				pages = append(pages, r.From+i*page)
			}
		}
		binary.Write(out, binary.LittleEndian, uint64(len(pages)))
		buf := make([]byte, 8+page)
		for _, at := range pages {
			binary.LittleEndian.PutUint64(buf, at)
			if _, err := mem.ReadAt(buf[8:], int64(at)); err != nil {
				clear(buf[8:]) // past the end of a mapped file
			}
			if _, err := out.Write(buf); err != nil {
				return err
			}
		}
	}
	return out.Flush()
}

// An image is the writable memory of a server at one moment.
type image struct {
	Regions []region
	Left    []span
	pages   []map[uint64][]byte // for each region
}

func (f *fork) memory() (*image, error) {
	c := exec.Command("vx", "machine", "exec", "--no-terminal", f.id, "--", program, "memory")
	c.Stderr = os.Stderr
	pipe, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	im, err := readImage(pipe)
	if err != nil {
		c.Process.Kill()
	}
	if bad := c.Wait(); err == nil {
		err = bad
	}
	return im, err
}

func readImage(from io.Reader) (*image, error) {
	in := bufio.NewReaderSize(from, 1<<20)
	line, err := in.ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("the server's memory cannot be read: %w", err)
	}
	im := &image{}
	if err := json.Unmarshal(line, im); err != nil {
		return nil, err
	}
	for range im.Regions {
		var n uint64
		if err := binary.Read(in, binary.LittleEndian, &n); err != nil {
			return nil, err
		}
		pages := make(map[uint64][]byte, n)
		for ; n > 0; n-- {
			buf := make([]byte, 8+page)
			if _, err := io.ReadFull(in, buf); err != nil {
				return nil, err
			}
			pages[binary.LittleEndian.Uint64(buf)] = buf[8:]
		}
		im.pages = append(im.pages, pages)
	}
	return im, nil
}

// A word is eight bytes of the server's memory that are not the same in two images.
type word struct {
	region string
	at     uint64
	a, b   uint64
}

// A verdict on two memories: every byte is compared, and every word that differs is in one of the two lists.
type memoryVerdict struct {
	Compared int            // bytes
	Differ   []word         // words that differ
	Left     map[string]int // words that differ where that means nothing, by the reason
}

func (v *memoryVerdict) String() string {
	s := fmt.Sprintf("%.1f MB of memory, %d words differ", float64(v.Compared)/(1<<20), len(v.Differ))
	for i, w := range v.Differ {
		if i == 4 {
			return s + ", ..."
		}
		s += fmt.Sprintf(", %s%#x: %#x not %#x", w.region, w.at, w.b, w.a)
	}
	return s
}

var nothing = make([]byte, page)

// compare holds a fork's memory against the real server's.
func compare(real, fork *image) (*memoryVerdict, error) {
	if len(real.Regions) != len(fork.Regions) {
		return nil, fmt.Errorf("the server has %d writable regions, not %d", len(fork.Regions), len(real.Regions))
	}
	left := append(slices.Clone(real.Left), fork.Left...)
	v := &memoryVerdict{Left: map[string]int{}}
	for i, r := range real.Regions {
		if s := fork.Regions[i]; r != s {
			return nil, fmt.Errorf("the region %x-%x %s is %x-%x %s in the fork", r.From, r.To, r.Name, s.From, s.To, s.Name)
		}
		for at := r.From; at < r.To; at += page {
			p, q := real.pages[i][at], fork.pages[i][at]
			if p == nil && q == nil {
				continue
			}
			v.Compared += page
			// A page that does not exist reads as zeros.
			if p == nil {
				p = nothing
			}
			if q == nil {
				q = nothing
			}
			if bytes.Equal(p, q) {
				continue
			}
			for o := uint64(0); o < page; o += 8 {
				x, y := binary.LittleEndian.Uint64(p[o:]), binary.LittleEndian.Uint64(q[o:])
				if x == y {
					continue
				}
				if why := reason(left, at+o); why != "" {
					v.Left[why]++
				} else {
					v.Differ = append(v.Differ, word{r.Name, at + o, x, y})
				}
			}
		}
	}
	return v, nil
}

// reason says why the word at an address is left out: all of it must be in one span. It is empty if it is not.
func reason(left []span, at uint64) string {
	for _, s := range left {
		if at >= s.From && at+8 <= s.To {
			return s.Why
		}
	}
	return ""
}
