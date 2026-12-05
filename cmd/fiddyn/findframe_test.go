package main

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"
)

// clockMem is a memory whose DWORD at counterAt rises 25 a second of fake time, another one 1000 a second, a third is constant.
type clockMem struct {
	now       *time.Time
	t0        time.Time
	counterAt uint32
	fastAt    uint32
	size      uint32
	base      uint32
}

func (m *clockMem) ReadAt(p []byte, addr uint32) error {
	for i := range p {
		p[i] = 0
	}
	put := func(at uint32, v uint32) {
		if at >= addr && at+4 <= addr+uint32(len(p)) {
			binary.LittleEndian.PutUint32(p[at-addr:], v)
		}
	}
	el := m.now.Sub(m.t0).Seconds()
	put(m.counterAt, uint32(1000+25*el))
	put(m.fastAt, uint32(1000+1000*el))
	put(m.counterAt+8, 777)
	return nil
}

func TestFindCountersPicksTheFrameCounter(t *testing.T) {
	now := time.Unix(0, 0)
	m := &clockMem{now: &now, t0: now, counterAt: 0x500010, fastAt: 0x500020}
	got := FindCounters(m, []Region{{0x500000, 0x500100}}, 2*time.Second,
		func(d time.Duration) { now = now.Add(d) }, func() time.Time { return now })
	if len(got) != 1 || got[0].Addr != 0x500010 {
		t.Fatalf("candidates %+v", got)
	}
	if got[0].Rate < 24 || got[0].Rate > 26 {
		t.Fatalf("rate %v", got[0].Rate)
	}
}

func TestParseMaps(t *testing.T) {
	maps := `00400000-005ba000 rwxp 00000000 00:00 0
10000000-10100000 r--p 00000000 00:00 0
20000000-20400000 rw-p 00000000 00:00 0
7ffe0000-80100000 rw-p 00000000 00:00 0
`
	rs := ParseMaps(strings.NewReader(maps))
	if len(rs) != 2 || rs[0].Lo != 0x400000 || rs[1].Lo != 0x20000000 {
		t.Fatalf("%+v", rs)
	}
}
