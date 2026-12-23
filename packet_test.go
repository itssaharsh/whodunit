package main

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// packet builds one TCP packet from 10.9.0.1:5000 to 10.9.0.2:6379 with a timestamp and one SACK block.
func packet(flags byte, seq, acked uint32, body string) []byte {
	opts := []byte{1, 1, 8, 10, 0, 0, 0, 7, 0, 0, 0, 9, 1, 1, 5, 10, 0, 0, 1, 0, 0, 0, 2, 0}
	p := make([]byte, 40, 100)
	p[0], p[8], p[9] = 0x45, 64, 6
	copy(p[12:], []byte{10, 9, 0, 1, 10, 9, 0, 2})
	binary.BigEndian.PutUint16(p[20:], 5000)
	binary.BigEndian.PutUint16(p[22:], 6379)
	binary.BigEndian.PutUint32(p[24:], seq)
	binary.BigEndian.PutUint32(p[28:], acked)
	p[32], p[33] = byte((20+len(opts))/4)<<4, flags
	p = append(append(p, opts...), body...)
	binary.BigEndian.PutUint16(p[2:], uint16(len(p)))
	binary.BigEndian.PutUint16(p[36:], checksum(p, 20))
	return p
}

// valid is true when the checksum over the packet, checksum field included, comes out as zero.
func valid(p []byte) bool { return checksum(p, 20) == 0 }

func TestParse(t *testing.T) {
	s, ok := parse(packet(ack|fin, 100, 50, "hello"), false)
	if !ok || s.port != 5000 || s.local != 6379 || s.addr != [4]byte{10, 9, 0, 1} || s.payload != 5 || s.end() != 106 {
		t.Fatalf("%+v %v", s, ok)
	}
	for _, bad := range [][]byte{nil, make([]byte, 39), packet(ack, 1, 1, "x")[:50]} {
		if _, ok := parse(bad, false); ok {
			t.Fatalf("parsed %d bytes of nothing", len(bad))
		}
	}
}

func TestRetarget(t *testing.T) {
	was := packet(ack, 100, 0xfffffff0, "odd")
	if !valid(was) {
		t.Fatal("the test's own packet is wrong")
	}
	now := retarget(was, 20, 0x20, 77)
	s, _ := parse(now, false)
	if s.ack != 0x10 || s.seq != 100 { // wraps
		t.Fatalf("ack %x seq %d", s.ack, s.seq)
	}
	if got := binary.BigEndian.Uint32(now[48:]); got != 77 {
		t.Fatalf("echo %d", got)
	}
	if got := saidAt(now, 20); got != 7 {
		t.Fatalf("its own time changed: %d", got)
	}
	if a, b := binary.BigEndian.Uint32(now[56:]), binary.BigEndian.Uint32(now[60:]); a != 0x120 || b != 0x220 {
		t.Fatalf("sack %x %x", a, b)
	}
	if !valid(now) || !valid(was) {
		t.Fatal("checksum")
	}
	if s, _ := parse(retarget(packet(syn, 5, 0, ""), 20, 9, 9), false); s.ack != 0 {
		t.Fatal("a first SYN acknowledges nothing")
	}
}

// slow does what retarget does, byte by byte and with a checksum by long division, so that the two can be held against
// each other.
func slow(p []byte, delta, echo uint32) []byte {
	p = bytes.Clone(p)
	at := int(p[0]&15) * 4
	acks := p[at+13]&ack != 0
	put := func(i int, v uint32) { copy(p[i:], []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}) }
	get := func(i int) uint32 {
		return uint32(p[i])<<24 | uint32(p[i+1])<<16 | uint32(p[i+2])<<8 | uint32(p[i+3])
	}
	if acks {
		put(at+8, get(at+8)+delta)
	}
	for i, end := at+20, at+int(p[at+12]>>4)*4; i < end && p[i] != 0; {
		if p[i] == 1 {
			i++
			continue
		}
		if p[i] == 8 && acks && echo != 0 {
			put(i+6, echo)
		}
		for j := i + 2; p[i] == 5 && j < i+int(p[i+1]); j += 4 {
			put(j, get(j)+delta)
		}
		i += int(p[i+1])
	}
	p[at+16], p[at+17] = 0, 0
	n := len(p) - at
	all := append(append(bytes.Clone(p[12:20]), 0, 6, byte(n>>8), byte(n)), p[at:]...)
	rest := 0
	for i, b := range all {
		rest = (rest + int(b)*(1+255*(1-i%2))) % 0xffff
	}
	if rest == 0 {
		rest = 0xffff
	}
	p[at+16], p[at+17] = byte(^rest>>8), byte(^rest)
	return p
}

func TestRetargetAgainstSlow(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	some := func(n int) []byte { b := make([]byte, n); rnd.Read(b); return b }
	for i := range 10000 {
		var opts []byte
		for _, o := range rnd.Perm(5)[:rnd.Intn(5)] {
			opts = append(opts, [][]byte{{1}, append([]byte{2, 4}, some(2)...), append([]byte{8, 10}, some(8)...), append([]byte{5, 10}, some(8)...), {4, 2}}[o]...)
		}
		opts = append(opts, make([]byte, -len(opts)&3)...)
		head := 20 + 4*rnd.Intn(3)
		p := append(append(some(head+20), opts...), some(rnd.Intn(60))...)
		p[0], p[9], p[head+12] = 0x40|byte(head/4), 6, byte((20+len(opts))/4)<<4
		binary.BigEndian.PutUint16(p[2:], uint16(len(p)))
		s, ok := parse(p, false)
		if !ok || s.head != head || s.payload != len(p)-head-20-len(opts) {
			t.Fatalf("packet %d is read as %+v", i, s)
		}
		delta, echo := rnd.Uint32(), rnd.Uint32()*uint32(rnd.Intn(2))
		if got, want := retarget(p, head, delta, echo), slow(p, delta, echo); !bytes.Equal(got, want) {
			t.Fatalf("packet %d: %x\nbecame %x\n   not %x", i, p, got, want)
		}
		p[rnd.Intn(head+20)] ^= 1 << rnd.Intn(8) // a damaged one is refused or read within its bounds
		if s, ok := parse(p, false); ok {
			if s.payload < 0 || s.head+20+s.payload > len(p) {
				t.Fatalf("damaged packet %d is read as %+v", i, s)
			}
			retarget(p, s.head, delta, echo)
		}
	}
}

func TestBefore(t *testing.T) {
	if !before(0xfffffff0, 5) || before(5, 0xfffffff0) || before(5, 5) {
		t.Fatal("wrap")
	}
}
