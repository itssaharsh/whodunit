package main

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	memory := func(words map[uint64]uint64, left ...span) *image {
		b := make([]byte, page)
		for at, v := range words {
			binary.LittleEndian.PutUint64(b[at-0x1000:], v)
		}
		return &image{[]region{{0x1000, 0x3000, "[heap]"}}, left, 0, []map[uint64][]byte{{0x1000: b}}}
	}
	real := memory(map[uint64]uint64{0x1010: 7, 0x1020: 1, 0x1100: 5}, span{0x1020, 0x1028, processor}, span{0x1104, 0x1108, nextAnswer})
	fork := memory(map[uint64]uint64{0x1010: 7, 0x1020: 2, 0x1100: 5})
	// The second page exists in the fork only: it holds nothing, which is what a page that does not exist holds.
	fork.pages[0][0x2000] = make([]byte, page)
	v, err := compare(real, fork)
	if err != nil || len(v.Differ) != 0 || v.Left[processor].Differ != 1 || v.Compared != 2*page-8 {
		t.Fatal(v, err)
	}
	// Stack that is dead in the fork only is stack the real server still uses.
	deeper := memory(map[uint64]uint64{0x1010: 9, 0x1020: 1, 0x1100: 5}, span{0x1000, 0x1018, deadStack})
	if v, _ := compare(real, deeper); len(v.Differ) != 1 || v.Differ[0].at != 0x1010 {
		t.Fatal(v)
	}
	real.Left = append(real.Left, span{0x1000, 0x1018, deadStack})
	if v, _ := compare(real, deeper); len(v.Differ) != 0 || v.Left[deadStack].Differ != 1 {
		t.Fatal(v)
	}
	// A word that is left out only in part still counts.
	v, _ = compare(real, memory(map[uint64]uint64{0x1010: 7, 0x1020: 1, 0x1100: 5 << 40}))
	if len(v.Differ) != 1 || v.Differ[0].at != 0x1100 || !strings.Contains(v.String(), "[heap]") {
		t.Fatal(v)
	}
	fork.Regions[0].To = 0x4000
	if _, err := compare(real, fork); err == nil {
		t.Fatal("a region that grew was not seen")
	}
}

// A server in a directory with the tool's name is not the tool.
func TestOurs(t *testing.T) {
	if !ours(shimFile) || !ours(shimArea) || ours("/root/whodunit/server") {
		t.Fatal("what is left out as the shim's is not the shim's")
	}
}
