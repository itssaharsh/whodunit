package main

import (
	"encoding/binary"
)

const (
	fin = 1
	syn = 2
	rst = 4
	ack = 16
)

// A conn names one TCP connection as the server sees it: the other side's address and port, and the server's port.
type conn struct {
	addr        [4]byte
	port, local uint16
}

// A segment is what a replay has to know of one TCP packet.
type segment struct {
	conn
	seq, ack uint32
	flags    byte
	head     int // where the TCP header starts
	payload  int
}

// end is the sequence number just after everything the segment says; SYN and FIN take one each.
func (s segment) end() uint32 {
	e := s.seq + uint32(s.payload)
	if s.flags&(syn|fin) != 0 {
		e++
	}
	return e
}

// parse reads an IPv4 TCP packet; false for anything else. fromServer says whose address is the other side's.
func parse(p []byte, fromServer bool) (segment, bool) {
	var s segment
	if len(p) < 40 || p[0]>>4 != 4 || p[9] != 6 {
		return s, false
	}
	h := int(p[0]&15) * 4
	total := int(binary.BigEndian.Uint16(p[2:]))
	if h < 20 || total > len(p) || h+20 > total {
		return s, false
	}
	data := int(p[h+12]>>4) * 4
	if data < 20 || h+data > total {
		return s, false
	}
	s.head, s.payload = h, total-h-data
	s.seq, s.ack, s.flags = binary.BigEndian.Uint32(p[h+4:]), binary.BigEndian.Uint32(p[h+8:]), p[h+13]
	from, to := binary.BigEndian.Uint16(p[h:]), binary.BigEndian.Uint16(p[h+2:])
	if fromServer {
		copy(s.addr[:], p[16:20])
		s.port, s.local = to, from
	} else {
		copy(s.addr[:], p[12:16])
		s.port, s.local = from, to
	}
	return s, true
}

// options calls f with the offset and kind of each TCP option of the packet.
func options(p []byte, h int, f func(at int, kind byte)) {
	end := h + int(p[h+12]>>4)*4
	for i := h + 20; i < end && p[i] != 0; {
		if p[i] == 1 {
			i++
			continue
		}
		if i+1 >= end || p[i+1] < 2 || i+int(p[i+1]) > end {
			return
		}
		f(i, p[i])
		i += int(p[i+1])
	}
}

// saidAt is the timestamp the sender put in the packet, 0 when it has none.
func saidAt(p []byte, h int) (ts uint32) {
	options(p, h, func(i int, kind byte) {
		if kind == 8 && p[i+1] == 10 {
			ts = binary.BigEndian.Uint32(p[i+2:])
		}
	})
	return ts
}

// retarget makes a recorded packet fit the fork: a fork's kernel picks another first sequence number for a new
// connection, so what the packet acknowledges moves by delta, and the timestamp it echoes is the fork's last one
// (0 leaves it alone). Linux drops a handshake whose echo it never said.
func retarget(p []byte, h int, delta, echo uint32) []byte {
	p = append([]byte(nil), p...)
	add := func(at int) { binary.BigEndian.PutUint32(p[at:], binary.BigEndian.Uint32(p[at:])+delta) }
	if p[h+13]&ack != 0 {
		add(h + 8)
	}
	options(p, h, func(i int, kind byte) {
		switch {
		case kind == 8 && p[i+1] == 10 && echo != 0 && p[h+13]&ack != 0:
			binary.BigEndian.PutUint32(p[i+6:], echo)
		case kind == 5: // selective acknowledgements name the server's bytes too
			for at := i + 2; at+4 <= i+int(p[i+1]); at += 4 {
				add(at)
			}
		}
	})
	binary.BigEndian.PutUint16(p[h+16:], 0)
	binary.BigEndian.PutUint16(p[h+16:], checksum(p, h))
	return p
}

// checksum is the TCP checksum of the packet, with the checksum field already zero.
func checksum(p []byte, h int) uint16 {
	total := int(binary.BigEndian.Uint16(p[2:]))
	sum := uint32(6) + uint32(total-h)
	for i := 12; i < 20; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(p[i:]))
	}
	for i := h; i < total; i += 2 {
		if i+1 == total {
			sum += uint32(p[i]) << 8
		} else {
			sum += uint32(binary.BigEndian.Uint16(p[i:]))
		}
	}
	for sum > 0xffff {
		sum = sum>>16 + sum&0xffff
	}
	return ^uint16(sum)
}

// before compares sequence numbers, which wrap.
func before(a, b uint32) bool { return int32(a-b) < 0 }
