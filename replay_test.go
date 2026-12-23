package main

import (
	"bytes"
	"net"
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

// fakeFork plays an agent in a fork whose kernel picked 5000 where the real one had picked 1000. A lossy one loses its answer once.
func fakeFork(t *testing.T, token []byte, answer string, lossy bool) (acks chan uint32) {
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
		for {
			n, from, err := c.ReadFromUDP(buf)
			if err != nil {
				return
			}
			m, _ := decode(buf[:n], token)
			say := func(m message) { c.WriteToUDP(m.encode(token), from) }
			switch m.kind {
			case 'Q':
				say(message{'R', in, out, 1, nil})
			case 'H':
				say(message{'S', in, out, 0, nil})
			case 'D':
				in = m.a
				s, _ := parse(m.body, false)
				acks <- s.ack
				switch {
				case s.flags&syn != 0:
					out++
					say(message{'E', out, in, 0, reply(syn|ack, 5000, 101, "")})
				case s.payload > 0 && answer != "":
					time.Sleep(20 * time.Millisecond) // the client's next packet must wait for this
					out++
					last = message{'E', out, in, 0, reply(ack, 5001, 105, answer)}
					if !lossy {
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
		answer                       string
		lossy                        bool
		same, other, missing, forced int
	}{{"PONG", false, 4, 0, 0, 0}, {"PONG", true, 4, 0, 0, 0}, {"PANG", false, 3, 1, 0, 0}, {"", false, 0, 0, 4, 1}} {
		t.Run("the fork says "+c.answer, func(t *testing.T) {
			acks := fakeFork(t, token, c.answer, c.lossy)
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
	fakeFork(t, token, "", false)
	if _, err := play(&fork{"test", "127.0.0.1"}, token, &window{from: place{n: 1}, to: place{n: 4, e: 2}}, 1); err == nil {
		t.Fatal("a fork of another point was taken")
	}
}

func each(log []entry) func(func(entry)) error {
	return func(do func(entry)) error {
		for _, x := range log {
			do(x)
		}
		return nil
	}
}

func TestBetween(t *testing.T) {
	log := []entry{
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
	if _, err := between(each(log[3:]), from, to); err == nil {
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
	log := func(do func(entry)) error {
		return readLog(bytes.NewReader(b.Bytes()[:b.Len()-1]), do) // cut short, as by a crash
	}
	if err := log(func(entry) { n++ }); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	if p, err := places(log); err != nil || len(p) != 1 || p[0].ID != "pnt_1" || p[0].n != 1 || p[0].at != 6 || p[0].resumed != 9 || !p[0].Still || p[0].At[0] != 7 {
		t.Fatalf("%+v", p)
	}
}

func TestParseWrites(t *testing.T) {
	all := parseWrites(strings.ReplaceAll(`READY
WRITE 16961
GIVEN 25825
#0  0x00007f36e4ee3799 in ?? () from target:/lib/x86_64-linux-gnu/libc.so.6
#1  0x00005612e7450797 in rename_session (id=<optimized out>,
    name=0x7fff "AB") at victim.c:15
#2  main () at victim.c:39
END
WRITE 5
`, "\t", ""))
	if len(all) != 1 || all[0].value != 16961 || all[0].given != 25825 || all[0].line() != "rename_session at victim.c:15" {
		t.Fatalf("%+v", all)
	}
}
