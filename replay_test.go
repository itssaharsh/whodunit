package main

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// reply turns a packet of the test around: from the server, with its own numbers.
func reply(flags byte, seq, acked uint32, body string) []byte {
	p := packet(flags, seq, acked, body)
	copy(p[12:], []byte{10, 9, 0, 2, 10, 9, 0, 1})
	copy(p[20:], []byte{6379 >> 8, 6379 & 255, 5000 >> 8, 5000 & 255})
	return p
}

// fakeFork plays an agent in a fork whose kernel picked 5000 where the real one had picked 1000. On its way one thing is
// lost once: its answer, the last packet before the answer, the word to open the gate, or the word that it is open. Or nothing is
// lost, and the gate opens slowly.
func fakeFork(t *testing.T, token []byte, answer, lost string) (acks chan uint32) {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: agentPort})
	if err != nil {
		t.Skip("the agent's port is taken here:", err)
	}
	t.Cleanup(func() { c.Close() })
	acks = make(chan uint32, 10)
	go func() {
		buf := make([]byte, 65536)
		var in, out uint64
		var last message
		shut := true
		for {
			n, from, err := c.ReadFromUDP(buf)
			if err != nil {
				return
			}
			m, _ := decode(buf[:n], token)
			say := func(m message) { c.WriteToUDP(m.encode(token), from) }
			lose := func(what string) bool {
				if lost != what {
					return false
				}
				lost = ""
				return true
			}
			switch m.kind {
			case 'G':
				if lose("slow") {
					time.Sleep(2500 * time.Millisecond)
				}
				if !lose("open it") {
					shut = false
					if !lose("it is open") {
						say(message{'O', in, out, 0, nil})
					}
				}
			case 'Q':
				say(message{'R', in, out, 1, nil})
			case 'H':
				say(message{'S', in, out, 0, nil})
			case 'D':
				s, _ := parse(m.body, false)
				if shut || m.a <= in || s.payload > 0 && lose("packet") {
					continue
				}
				in = m.a
				acks <- s.ack
				switch {
				case s.flags&syn != 0:
					out++
					say(message{'E', out, in, 0, reply(syn|ack, 5000, 101, "")})
				case s.payload > 0 && answer != "":
					time.Sleep(20 * time.Millisecond) // the client's next packet must wait for this
					out++
					last = message{'E', out, in, 0, reply(ack, 5001, 105, answer)}
					if !lose("answer") {
						say(last)
					}
				}
			case 'W':
				if m.a == out-1 {
					say(last)
				}
			}
		}
	}()
	return acks
}

func TestPlay(t *testing.T) {
	token := []byte("12345678")
	log := []entry{
		{'I', 0, 1, 0, packet(syn, 100, 0, "")},
		{'E', 1, 1, 1, reply(syn|ack, 1000, 101, "")},
		{'I', 2, 2, 0, packet(ack, 101, 1001, "")},
		{'I', 3, 3, 0, packet(ack, 101, 1001, "PING")},
		{'E', 4, 3, 2, reply(ack, 1001, 105, "PONG")},
		{'I', 5, 4, 0, packet(ack, 105, 1005, "")},
	}
	for _, c := range []struct {
		answer, lost                 string
		same, other, missing, forced int
	}{{"PONG", "", 4, 0, 0, 0}, {"PONG", "answer", 4, 0, 0, 0}, {"PONG", "packet", 4, 0, 0, 0}, {"PONG", "open it", 4, 0, 0, 0}, {"PONG", "it is open", 4, 0, 0, 0}, {"PONG", "slow", 4, 0, 0, 0},
		{"PANG", "", 3, 1, 0, 0}, {"", "", 0, 0, 4, 1}} {
		t.Run("the fork says "+c.answer+", lost: "+c.lost, func(t *testing.T) {
			acks := fakeFork(t, token, c.answer, c.lost)
			w, err := between(each(log), place{}, place{n: 4, e: 2})
			if err != nil {
				t.Fatal(err)
			}
			o, err := play(&fork{"test", "127.0.0.1"}, token, w, 1)
			if err != nil {
				t.Fatal(err)
			}
			if o.Same != c.same || o.Other != c.other || o.Missing != c.missing || o.Forced != c.forced || o.Opened != 1 || o.Ended != 4 {
				t.Fatalf("%+v", o)
			}
			if o.faithful() != (c.answer == "PONG") {
				t.Fatal("wrong verdict")
			}
			for _, want := range []uint32{0, 5001, 5001, 5005} {
				if got := <-acks; got != want {
					t.Fatalf("the fork was told %d, not %d", got, want)
				}
			}
		})
	}
	fakeFork(t, token, "", "")
	if _, err := play(&fork{"test", "127.0.0.1"}, token, &window{from: place{n: 1}, to: place{n: 4, e: 2}}, 1); err == nil || !strings.Contains(err.Error(), "the copy is at") {
		t.Fatal("a fork of another point was taken:", err)
	}
	for _, bad := range []outcome{{Forced: 1}, {Other: 1}, {Missing: 1}} {
		if bad.faithful() {
			t.Errorf("%+v is taken for faithful", bad)
		}
	}
}

// A copy that is stopped on the way goes on from there, with the numbers its own kernel picked. It can have said a thing already that the
// real server said only after the stop: the handshake's answer, or a reply.
func TestPlayInSteps(t *testing.T) {
	token := []byte("12345678")
	log := []entry{
		{'I', 0, 1, 0, packet(syn, 100, 0, "")},
		{'E', 1, 1, 1, reply(syn|ack, 1000, 101, "")},
		{'I', 2, 2, 0, packet(ack, 101, 1001, "")},
		{'I', 3, 3, 0, packet(ack, 101, 1001, "PING")},
		{'E', 4, 3, 2, reply(ack, 1001, 105, "PONG")},
		{'I', 5, 4, 0, packet(ack, 105, 1005, "")},
	}
	for _, c := range []struct {
		stop place
		said uint64 // by the copy at the stop
		same int    // after it
	}{{place{n: 1}, 1, 4}, {place{n: 1, e: 1}, 1, 4}, {place{n: 2, e: 1}, 1, 4}, {place{n: 3, e: 1}, 2, 0}, {place{n: 3, e: 2}, 2, 0}} {
		t.Run(fmt.Sprintf("at %d, %d", c.stop.n, c.stop.e), func(t *testing.T) {
			acks := fakeFork(t, token, "PONG", "")
			here, all := place{copied: &copied{}}, outcome{}
			c.stop.at = int64(100 * time.Millisecond) // by then the copy has said what it has to say
			for _, next := range []place{c.stop, {n: 4, e: 2}} {
				w, err := between(each(log), here, next)
				if err != nil {
					t.Fatal(err)
				}
				o, err := play(&fork{"test", "127.0.0.1"}, token, w, 1)
				if err != nil || !o.faithful() {
					t.Fatal(o, err)
				}
				if all.add(o); next.n == 4 && o.Same != c.same || next.n != 4 && o.left.e != c.said {
					t.Fatalf("%+v", o)
				}
				here, here.copied = next, &o.left
			}
			if all.Packets != 4 {
				t.Fatal(all)
			}
			for _, want := range []uint32{0, 5001, 5001, 5005} {
				if got := <-acks; got != want {
					t.Fatalf("the fork was told %d, not %d", got, want)
				}
			}
		})
	}
}

func each(log []entry) func(func(entry) bool) error { return (&window{log: log}).each }

func TestBetween(t *testing.T) {
	log := []entry{
		{'I', 0, 1, 0, packet(ack, 1, 1, "before")},
		{'E', 0, 1, 1, reply(ack, 1000, 1, "old")},
		{'X', 0, 0, 0, []byte("abcd")},
		{'I', 0, 2, 0, packet(ack, 1, 1, "in")},
		{'X', 0, 0, 4, []byte("efgh")},
		{'E', 0, 2, 2, reply(ack, 1003, 1, "out")},
		{'I', 0, 3, 0, packet(ack, 1, 1, "late")},
	}
	from, to := place{n: 1, e: 1}, place{n: 2, e: 2}
	from.At, to.At = []uint64{2}, []uint64{6}
	w, err := between(each(log), from, to)
	if err != nil || len(w.log) != 4 {
		t.Fatal(w.log, err)
	}
	for _, d := range w.sides {
		if !d.said || d.sent != 1003 {
			t.Fatalf("%+v", d)
		}
	}
	if _, err := between(each(log[4:]), from, to); err == nil {
		t.Fatal("a packet that is gone was not missed")
	}
}

func TestSaidAgain(t *testing.T) {
	p := &player{sides: map[conn]*side{}}
	first := entry{'E', 0, 1, 1, reply(ack, 1000, 1, "+OK")}
	w := &window{sides: map[conn]side{}}
	w.before(first)
	for c, s := range w.sides {
		s.streams = []*stream{{}}
		p.sides[c] = &s
	}
	p.expect(first)
	p.expect(entry{'E', 0, 1, 2, reply(ack, 1000, 1, "+OK:12")})
	for _, s := range p.sides {
		if got := string(s.streams[0].data); got != ":12" {
			t.Fatalf("%q is expected in the window", got)
		}
	}
}

func TestUnsaid(t *testing.T) {
	for _, c := range []struct {
		sent, seq uint32
		body      string
		from      uint32
		left      string
	}{{5, 5, "new", 5, "new"}, {5, 3, "abNEW", 5, "NEW"}, {9, 3, "old", 6, ""}, {1, 0xffffffff, "abNEW", 1, "NEW"}} {
		if seq, body := unsaid(c.sent, c.seq, []byte(c.body)); seq != c.from || string(body) != c.left {
			t.Errorf("of %q at %d, %d said: %q at %d is left, not %q at %d", c.body, c.seq, c.sent, body, seq, c.left, c.from)
		}
	}
}

func TestSpoil(t *testing.T) {
	log := []entry{{'I', 0, 1, 0, packet(ack, 1, 1, "first")}, {'I', 0, 2, 0, packet(ack, 6, 1, "second")}}
	w, _ := between(each(log), place{}, place{n: 2})
	w.spoil()
	if bad := w.log; !bytes.Equal(bad[0].body, log[0].body) || bytes.Equal(bad[1].body, log[1].body) || !valid(bad[1].body) {
		t.Fatal("not one byte of the second packet")
	}
}

func TestLog(t *testing.T) {
	var b bytes.Buffer
	for _, x := range []entry{{'I', 5, 1, 0, []byte("one")}, {'P', 6, 1, 0, []byte(`{"id":"pnt_1","still":true,"at":[7]}`)}, {'O', 9, 1, 0, nil}, {'E', 10, 1, 1, []byte("two")}} {
		if err := x.write(&b); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	log := func(do func(entry) bool) error {
		return readLog(bytes.NewReader(b.Bytes()[:b.Len()-1]), do) // cut short, as by a crash
	}
	if err := log(func(entry) bool { n++; return false }); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	if p, err := places(log); err != nil || len(p) != 1 || p[0].ID != "pnt_1" || p[0].n != 1 || p[0].at != 6 || p[0].resumed != 9 || !p[0].Still || p[0].At[0] != 7 {
		t.Fatalf("%+v", p)
	}
}

// To find the points and to read a step, no more of the log is read than needed: here the rest of two parts is damaged.
func TestReadNoMore(t *testing.T) {
	rec := recording{dir: t.TempDir()}
	damaged := bytes.Repeat([]byte{0xff}, 1<<18)
	for i, part := range [][]entry{
		{{'P', 10, 0, 0, []byte(`{"id":"a"}`)}, {'O', 11, 0, 0, nil}, {'I', 12, 1, 0, []byte("one")}},
		{{'O', 21, 1, 0, nil}, {'P', 20, 1, 0, []byte(`{"id":"b"}`)}},
		{{'P', 30, 1, 0, []byte(`{"id":"c"}`)}, {'O', 31, 1, 0, nil}, {'I', 32, 2, 0, []byte("two")}},
		{{'P', 40, 2, 0, []byte(`{"id":"d"}`)}, {'O', 41, 2, 0, nil}},
	} {
		var b bytes.Buffer
		for _, x := range part {
			x.write(&b)
		}
		if i%2 == 1 {
			b.Write(damaged)
		}
		if err := os.WriteFile(rec.part(i+1), b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	all, err := places(rec.each)
	if err != nil || len(all) != 4 {
		t.Fatal(all, err)
	}
	for i, resumed := range []int64{11, 21, 31, 41} { // b and c are at the same place, and each has its own moment
		if all[i].resumed != resumed {
			t.Errorf("%s went on at %d, not %d", all[i].ID, all[i].resumed, resumed)
		}
	}
	if w, err := between(rec.each, all[2], all[3]); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Error("a damaged part was read as whole:", w, err)
	}
	os.WriteFile(rec.part(2), nil, 0o600)
	if w, err := between(rec.each, all[0], place{n: 1}); err != nil || len(w.log) != 1 {
		t.Error("the part after the step was read to its end:", w, err)
	}
}

func TestParseWrites(t *testing.T) {
	all := parseWrites(strings.ReplaceAll(`READY
WRITE 16961
GIVEN 25825
FROM r 9 0200a49a0a0900010000000000000000000000000000000000000000000000 4e20313720784142
#0  0x00007f36e4ee3799 in ?? () from target:/lib/x86_64-linux-gnu/libc.so.6
#1  0x00005612e7450797 in rename_session (id=<optimized out>,
    name=0x7fff "AB") at victim.c:15
#2  main () at victim.c:39
END
WRITE 5
`, "\t", ""))
	if in := all[0].input; in == nil || in.kind != 'r' || in.size != 9 || !in.ip || in.who != [6]byte{10, 9, 0, 1, 0xa4, 0x9a} || string(in.data) != "N 17 xAB" {
		t.Fatalf("%+v", in)
	}
	if len(all) != 1 || all[0].value != 16961 || all[0].given != 25825 || all[0].line() != "rename_session at victim.c:15" {
		t.Fatalf("%+v", all)
	}
}

func TestPlaceOfWrite(t *testing.T) {
	// The register stops one instruction late: in the next line, or already outside a function put into this one.
	one := func(at, frame string) string {
		return parseWrites("WRITE 1\nGIVEN 2\nAT " + at + "\n" + frame + "\nEND\n")[0].line()
	}
	if s := one("close_it\t../lib/net.c:252", "#0  close_it (m=0x5) at ../lib/net.c:256"); s != "close_it at ../lib/net.c:252" {
		t.Fatal(s)
	}
	if s := one("small\tnet.c:9", "#0  0x01 in big (m=0x5) at net.c:80"); s != "small at net.c:9" {
		t.Fatal(s)
	}
	if s := one("Stats::add(int, int)\tstats.cpp:8", "#0  Stats::add (this=0x5, a=41, b=2) at stats.cpp:9"); s != "Stats::add at stats.cpp:8" {
		t.Fatal(s)
	}
	if s := one("atoi\t/usr/include/stdlib.h:483", "#0  handle (b=0x5) at server.c:9"); s != "handle at server.c:9" {
		t.Fatal(s)
	}
}

// Who gave it the value it has? The last one who did, and not one who did so before it was changed again.
func TestLately(t *testing.T) {
	is := func(from ...int) func(int) (bool, error) { // it holds from the first on, not from the second on, and so on
		return func(i int) (bool, error) {
			n, _ := slices.BinarySearch(from, i+1)
			return n%2 == 1, nil
		}
	}
	for _, c := range []struct {
		from []int
		want int
	}{{[]int{12, 20, 27}, 27}, {[]int{1}, 1}, {[]int{29}, 29}, {[]int{17}, 17}, {[]int{3, 26, 28}, 28}} {
		if low, high, err := lately(0, 29, is(c.from...)); err != nil || high != c.want || low != high-1 {
			t.Errorf("%v: between %d and %d (%v)", c.from, low, high, err)
		}
	}
}

func TestCondition(t *testing.T) {
	for question, want := range map[string][]string{
		"server.dirty > 1000000":        {"server.dirty", ">", "1000000"},
		"a->b[0].count<-3":              {"a->b[0].count", "<", "-3"},
		"db.config->listeners[0].c >=0": {"db.config->listeners[0].c", ">=", "0"},
		"p->flags":                      nil,
	} {
		m := condition.FindStringSubmatch(question)
		if want == nil && m != nil || want != nil && !slices.Equal(m[1:], want) {
			t.Fatal(question, m)
		}
	}
	signed, plain := variable{size: 4, signed: true}, variable{size: 4}
	for _, c := range []struct {
		v     variable
		x     uint64
		op, n string
		want  bool
	}{{signed, 0xffffff33, "<", "0", true}, {plain, 0xffffff33, "==", "-205", true}, {plain, 0xffffff33, ">", "4", true}, {signed, 7, "==", "0x7", true}, {signed, 7, ">=", "8", false}} {
		if q, err := c.v.test(c.op, c.n); err != nil || q.holds(c.x) != c.want {
			t.Fatal(c, err)
		}
	}
	if q, _ := signed.test("<", "-3"); q.expression != "*(signed int*)0x0 < (signed long)0xfffffffffffffffd" {
		t.Fatal(q.expression)
	}
	if _, err := plain.test("<", "0"); err == nil {
		t.Fatal("a number without a sign below zero")
	}
	if a, b := signed.show(0xffffff33), plain.show(0xffffff33); a != "-205" || b != "4294967091 (-205 with a sign)" {
		t.Fatal(a, b)
	}
}

func TestSince(t *testing.T) {
	below := func(x uint64) bool { return int64(x) < 0 }
	for _, c := range []struct {
		wrote []int64
		want  int
	}{{[]int64{1, 0, -1, -2}, 2}, {[]int64{-1, 0, -1}, 2}, {[]int64{-1, -2}, 0}, {[]int64{-1, 0}, 2}, {nil, 0}} {
		var all []write
		for _, x := range c.wrote {
			all = append(all, write{value: uint64(x)})
		}
		if got := since(all, below); got != c.want {
			t.Errorf("%v: %d, not %d", c.wrote, got, c.want)
		}
	}
}

func TestUntil(t *testing.T) {
	at := func(s int) place { return place{at: time.Date(2026, 12, 23, 14, 3, s, 0, time.Local).UnixNano()} }
	all := []place{at(1), at(2), at(3)}
	if some, err := until(all, "14:03:01.5"); err != nil || len(some) != 2 {
		t.Fatal(some, err)
	}
	for _, s := range []string{"14:03:04", "14:03:00", "soon"} {
		if some, err := until(all, s); err == nil {
			t.Fatal(s, some)
		}
	}
}

func TestWithout(t *testing.T) {
	other := packet(ack, 7, 7, "SET")
	other[20]++ // another port
	toOther := reply(ack, 7, 10, "+OK")
	toOther[22]++
	log := []entry{{'I', 0, 11, 0, packet(ack, 1, 1, "SPOP")}, {'E', 1, 11, 5, reply(ack, 1, 5, "+OK")}, {'I', 2, 12, 0, other}, {'X', 3, 0, 0, []byte("answer")}, {'I', 4, 13, 0, packet(ack, 5, 4, "")},
		{'E', 4, 12, 6, toOther}, {'I', 5, 14, 0, other}} // the server said the last word before it was given number 13
	s, _ := parse(log[0].body, false)
	w, gone := (&window{from: place{n: 10}, to: place{n: 14, stop: stop{standing: standing{At: []uint64{6}}}}, log: log}).without([6]byte{s.addr[0], s.addr[1], s.addr[2], s.addr[3], byte(s.port >> 8), byte(s.port)})
	if gone != 2 || w.to.n != 12 || len(w.to.At) != 0 || len(w.log) != 3 || w.log[0].n != 11 || w.log[1].n != 11 || w.log[2].n != 12 {
		t.Fatalf("%d left out: %+v", gone, w)
	}
}

func TestSpread(t *testing.T) {
	if got := spread(9); !slices.Equal(got, []int{4, 2, 6, 1, 3, 5, 7}) {
		t.Fatal(got)
	}
	if len(spread(2)) != 0 {
		t.Fatal("there is nothing between two points")
	}
}

// Several clients, their packets one right after the other. What a thread read is told from what the others had sent by then.
func TestInputWords(t *testing.T) {
	from := func(client byte, flags byte, seq uint32, body string) []byte {
		p := packet(flags, seq, 1, body)
		p[15] = client
		return p
	}
	var log []entry
	for i, p := range [][]byte{
		from(1, syn, 99, ""), from(2, ack, 7, "INCR a"), from(1, ack, 100, "\xe0"), from(3, ack, 7, "INCR a"), from(1, ack, 101, "\x00INCR a"),
		from(2, ack, 13, "SET b"), from(3, ack, 13, "DEL c"), from(2, ack, 13, "SET b"), from(3, fin|ack, 18, ""), from(2, ack, 18, "SET z"),
	} {
		log = append(log, entry{'I', int64(i+1) * 1e6, uint64(i + 1), 0, p})
	}
	who := func(client byte) [6]byte { return [6]byte{10, 9, 0, client, 5000 >> 8, 5000 & 255} }
	at := func(ms int64) string { return ", sent at " + clockTime((ms+1)*1e6) }
	for want, in := range map[string]*input{
		"\"INCR a\" from 10.9.0.2:5000" + at(1):                          {'r', 6, who(2), true, []byte("INCR a")},
		"\"INCR a\" from 10.9.0.3:5000" + at(3):                          {'r', 6, who(3), true, []byte("INCR a")},
		"\"SET b\" from 10.9.0.2:5000" + at(5):                           {'r', 5, who(2), true, []byte("SET b")},  // sent twice
		"\"\\x00INCR a\" from 10.9.0.1:5000" + at(4):                     {'r', 6, who(1), true, []byte("INCR a")}, // read in two pieces
		"\"SET z\" from 10.9.0.2:5000":                                   {'r', 5, who(2), true, []byte("SET z")},  // after the nth packet
		"a new connection from 10.9.0.1:5000" + at(0):                    {'a', 0, who(1), true, nil},
		"the end of the connection from 10.9.0.3:5000" + at(8):           {'r', 0, who(3), true, nil},
		"a connection that broke off, ECONNRESET":                        {'r', -104, [6]byte{}, false, nil},
		"\"" + strings.Repeat("v", 120) + "\" (the first of 4096 bytes)": {'r', 4096, [6]byte{}, false, bytes.Repeat([]byte("v"), 128)},
	} {
		if got := in.words(log, 9); got != want {
			t.Errorf("%s, not %s", got, want)
		}
	}
}
