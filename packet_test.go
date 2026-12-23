package main

import (
	"encoding/binary"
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

func TestBefore(t *testing.T) {
	if !before(0xfffffff0, 5) || before(5, 0xfffffff0) || before(5, 5) {
		t.Fatal("wrap")
	}
}
