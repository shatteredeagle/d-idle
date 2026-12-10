package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/mem"
)

// Region is a readable range of the process.
type Region struct{ Lo, Hi uint32 }

// ParseMaps keeps the writable private mappings below 2 GB of at most 256 MB (the shape serverPlayer in internal/cheat
// scans): the frame counter is a plain DWORD in the image data or the heap.
func ParseMaps(r io.Reader) []Region {
	var out []Region
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 2 || !strings.HasPrefix(fs[1], "rw") {
			continue
		}
		var lo, hi uint64
		if n, _ := fmt.Sscanf(fs[0], "%x-%x", &lo, &hi); n != 2 {
			continue
		}
		if lo < 0x10000 || hi > 0x80000000 || hi <= lo || hi-lo > 0x10000000 {
			continue
		}
		out = append(out, Region{uint32(lo), uint32(hi)})
	}
	return out
}

// Candidate is a DWORD that rose by about 25 a second over two intervals.
type Candidate struct {
	Addr       uint32
	V0, V1, V2 uint32
	Rate       float64 // per second over the whole span
}

// FindCounters looks for DWORDs that count frames: read all regions, wait gap, keep the DWORDs that rose by 25 x gap
// (-40 / +20 percent: a loaded game runs slow, never fast), wait gap, keep those that rose again by about the same.
// clock and sleep are injectable. Read only.
func FindCounters(src mem.Source, regs []Region, gap time.Duration, sleep func(time.Duration), clock func() time.Time) []Candidate {
	if sleep == nil {
		sleep = time.Sleep
	}
	if clock == nil {
		clock = time.Now
	}
	type snap struct {
		lo  uint32
		buf []byte
	}
	var snaps []snap
	for _, r := range regs {
		buf := make([]byte, r.Hi-r.Lo)
		if src.ReadAt(buf, r.Lo) != nil {
			continue
		}
		snaps = append(snaps, snap{r.Lo, buf})
	}
	t0 := clock()
	sleep(gap)
	type cand struct {
		addr   uint32
		v0, v1 uint32
	}
	var cs []cand
	t1 := clock()
	dt1 := t1.Sub(t0).Seconds()
	lo, hi := 25*dt1*0.6, 25*dt1*1.2
	for _, sn := range snaps {
		cur := make([]byte, len(sn.buf))
		if src.ReadAt(cur, sn.lo) != nil {
			continue
		}
		for o := 0; o+4 <= len(cur); o += 4 {
			a, b := binary.LittleEndian.Uint32(sn.buf[o:]), binary.LittleEndian.Uint32(cur[o:])
			if b > a && b < 0x7fffffff {
				if d := float64(b - a); d >= lo && d <= hi {
					cs = append(cs, cand{sn.lo + uint32(o), a, b})
				}
			}
		}
	}
	snaps = nil
	sleep(gap)
	t2 := clock()
	dt2 := t2.Sub(t1).Seconds()
	var out []Candidate
	for _, c := range cs {
		v2, err := mem.U32(src, c.addr)
		if err != nil || v2 <= c.v1 {
			continue
		}
		d1, d2 := float64(c.v1-c.v0), float64(v2-c.v1)
		r1, r2 := d1/dt1, d2/dt2
		if math.Abs(r1-r2) > 0.25*math.Max(r1, r2) || r2 < 15 || r2 > 30 {
			continue
		}
		out = append(out, Candidate{c.addr, c.v0, c.v1, v2, float64(v2-c.v0) / t2.Sub(t0).Seconds()})
	}
	sort.Slice(out, func(i, j int) bool {
		di, dj := math.Abs(out[i].Rate-25), math.Abs(out[j].Rate-25)
		if di != dj {
			return di < dj
		}
		return out[i].Addr < out[j].Addr
	})
	return out
}
