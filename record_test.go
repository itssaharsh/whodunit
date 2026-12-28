package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRoom(t *testing.T) {
	const gib = 1 << 30
	for _, c := range []struct {
		pool string
		want int64
	}{
		// What a pool of 160 GiB said: 64 handed to the worker, 37.75 of them used.
		{`{"reserve":68719476736,"volumes":[{"by":[{"handed":68719476736,"node":"worker-0","used":40533753856}],"handed":68719476736,"size":171798691840,"used":40533753856,"volume":"local"}]}`, 160*gib - 40533753856 - 64*gib},
		// Nothing is left but the reserve.
		{`{"reserve":17179869184,"volumes":[{"size":34359738368,"by":[{"node":"a","handed":34359738368,"used":17179869184}]}]}`, 0},
		// The fuller of two workers counts, and neither has what the other was handed.
		{`{"reserve":68719476736,"volumes":[{"size":429496729600,"by":[{"node":"a","handed":214748364800,"used":0},{"node":"b","handed":214748364800,"used":107374182400}]}]}`, 36 * gib},
	} {
		var p pool
		if err := json.Unmarshal([]byte(c.pool), &p); err != nil {
			t.Fatal(err)
		}
		if got := p.room(); got != c.want {
			t.Fatalf("%s: %d, not %d", c.pool, got, c.want)
		}
	}
}

func TestLogLimit(t *testing.T) {
	r := &recorder{rec: recording{dir: t.TempDir()}, limit: 1000}
	packets := func(from, to uint64) {
		for n := from; n <= to; n++ {
			r.note(entry{'I', 0, n, 0, make([]byte, 100-entryHead)})
		}
	}
	point := func(id string, n uint64) {
		if err := r.turn(); err != nil {
			t.Fatal(err)
		}
		r.parts[len(r.parts)-1].points = []string{id}
		r.note(entry{'P', 1, n, 0, []byte(`{"id":"` + id + `"}`)})
	}
	point("a", 0)
	packets(1, 4)
	point("b", 4)
	packets(5, 8)
	point("c", 8)
	packets(9, 10) // more than 1,000 bytes now: the oldest part goes
	if err := r.flush(); err != nil {
		t.Fatal(err)
	}
	all, err := places(r.rec.each)
	if err != nil || len(all) != 2 || all[0].ID != "b" || len(r.gone) != 1 || r.gone[0] != "a" {
		t.Fatal(all, r.gone, err)
	}
	if _, err := between(r.rec.each, all[0], all[1]); err != nil {
		t.Fatal(err)
	}
	packets(11, 30) // no point comes, and the last part alone is too large
	point("d", 30)
	if err := r.flush(); err != nil {
		t.Fatal(err)
	}
	if all, err = places(r.rec.each); err != nil || len(all) != 1 || all[0].ID != "d" {
		t.Fatal(all, err)
	}
	if files, _ := os.ReadDir(r.rec.dir); len(files) != 2 {
		t.Fatal(files)
	}
}

// A network may deliver an answer twice. The second one must not become the place of the next point.
func TestPlaceComesOnce(t *testing.T) {
	token := []byte("12345678")
	agent, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	go func() {
		buf := make([]byte, 100)
		for place := uint64(1); ; place++ {
			n, from, err := agent.ReadFromUDP(buf)
			if err != nil {
				return
			}
			m, _ := decode(buf[:n], token)
			for range 2 {
				agent.WriteToUDP(message{'S', place, 0, m.a<<1 | 1, nil}.encode(token), from)
			}
		}
	}()
	c, err := net.DialUDP("udp4", nil, agent.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for k := uint64(1); k <= 3; k++ {
		if s, err := ask(c, token, message{kind: 'H', a: k}, 'S', time.Second); err != nil || s.a != k {
			t.Fatalf("point %d is put at place %d (%v)", k, s.a, err)
		}
	}
}

// The word to shut the gate may come twice too. The second one must not shut it when it is open again: nobody would come.
func TestShutsOnce(t *testing.T) {
	s, err := openShim(filepath.Join(t.TempDir(), "shim"))
	if err != nil {
		t.Fatal(err)
	}
	a := &agent{shim: s, udp: -1}
	for _, c := range []struct {
		word uint64
		shut bool
	}{{1, true}, {1, false}, {2, true}, {1, false}, {3, true}} {
		a.shut = false
		if a.heard(message{kind: 'H', a: c.word}, nil); a.shut != c.shut {
			t.Errorf("word %d: shut is %v", c.word, a.shut)
		}
	}
}

// The past gets coarser from its old end, and neither the first point nor the newest go.
func TestThin(t *testing.T) {
	var p points
	for n := range 100 {
		p.all = append(p.all, fmt.Sprint(n))
	}
	went := map[string]bool{}
	for _, want := range []int{29, 29, 0} { // of 100 points two stretches can go, and 42 are left
		gone := p.thin()
		if len(gone) != want {
			t.Fatalf("%d points go, not %d", len(gone), want)
		}
		for _, id := range gone {
			if went[id] {
				t.Fatal("a point went twice:", id)
			}
			went[id] = true
		}
	}
	if left := strings.Join(p.all[:3], " "); left != "0 30 60" || len(p.all) != 42 {
		t.Fatalf("%d are left, first %s", len(p.all), left)
	}
	p.forget([]string{"0", "1", "30"}) // the log's oldest parts went; 1 had gone before
	if p.all[0] != "60" || p.coarse != 0 {
		t.Fatalf("%s is the first, after %d coarse ones", p.all[0], p.coarse)
	}
}

// Only the last captures count, and one slow one among them does not.
func TestSlow(t *testing.T) {
	var r recorder
	for n, c := range []struct {
		wait time.Duration
		slow bool
	}{{2 * longWait, false}, {longWait / 2, false}, {2 * longWait, true}} {
		times := settle
		if n == 0 {
			times-- // too few to say
		}
		for range times {
			r.shut = append(r.shut, c.wait)
		}
		if n == 1 {
			r.shut[len(r.shut)-1] = 5 * longWait
		}
		if r.slow() != c.slow {
			t.Errorf("after %d waits of %s: slow is %v", len(r.shut), c.wait, !c.slow)
		}
	}
}

// Without root there is no device and no recording. That must come out before the server is started in the machine.
func TestNoDevice(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can make the device")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "vx"), []byte("#!/bin/sh\n"+`echo "$*" >> "${0%/*}/did"; echo '{"address": "10.64.0.2"}'`+"\n"), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	err := recordMain([]string{"-machine", "mch_1", "-dir", filepath.Join(dir, "recording"), "--", "server"})
	did, _ := os.ReadFile(filepath.Join(dir, "did"))
	if err == nil || string(did) != "machine get mch_1 --json\n" {
		t.Fatalf("%v; vx was told %q", err, did)
	}
	if _, err := os.Stat(filepath.Join(dir, "recording")); err == nil {
		t.Fatal("it left a recording")
	}
}
