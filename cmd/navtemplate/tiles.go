package main

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// DS1 and DT1 readers, from the public file formats (layer order and version gates as the d2d fork's DRLG notes
// describe game.exe's loader, docs/research/d2-level-generation-chunks-2026-12-07.md "Sources read").

// ds1 is a preset map: (W x H) cells, W and H including the shared right / bottom edge row.
type ds1 struct {
	Version int
	W, H    int
	Walls   [][]uint32 // per wall layer, W*H tile words
	Orients [][]uint32 // per wall layer, W*H orientations
	Floors  [][]uint32
}

type rd struct {
	b   []byte
	off int
	err error
}

func (r *rd) i32() int {
	if r.err != nil || r.off+4 > len(r.b) {
		r.err = errors.New("short file")
		return 0
	}
	v := int32(binary.LittleEndian.Uint32(r.b[r.off:]))
	r.off += 4
	return int(v)
}

func (r *rd) stream(n int) []uint32 {
	if r.err != nil || n < 0 || r.off+4*n > len(r.b) {
		r.err = errors.New("short layer")
		return nil
	}
	out := make([]uint32, n)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(r.b[r.off+4*i:])
	}
	r.off += 4 * n
	return out
}

// orientV6 maps a v < 7 orientation to the v7 numbering (the community table; S: game.exe's own table is not read).
var orientV6 = []uint32{0x00, 0x01, 0x02, 0x01, 0x02, 0x03, 0x03, 0x05, 0x05, 0x06, 0x06, 0x07, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F, 0x10, 0x11, 0x12, 0x14}

func parseDS1(b []byte) (*ds1, error) {
	r := &rd{b: b}
	d := &ds1{Version: r.i32()}
	d.W, d.H = r.i32()+1, r.i32()+1
	v := d.Version
	if v >= 8 {
		r.i32() // act
	}
	sub := 0
	if v >= 10 {
		sub = r.i32()
	}
	if v >= 3 {
		n := r.i32()
		for i := 0; i < n && r.err == nil; i++ {
			for r.off < len(r.b) && r.b[r.off] != 0 {
				r.off++
			}
			r.off++
		}
	}
	if v >= 9 && v <= 13 {
		r.off += 8
	}
	if r.err != nil {
		return nil, r.err
	}
	if v < 4 {
		return nil, fmt.Errorf("ds1 version %d not read", v)
	}
	nw, nf := r.i32(), 1
	if v >= 16 {
		nf = r.i32()
	}
	if nw < 0 || nw > 8 || nf < 0 || nf > 4 || d.W <= 0 || d.H <= 0 || d.W*d.H > 1<<20 {
		return nil, fmt.Errorf("ds1 bad counts %d walls %d floors %dx%d", nw, nf, d.W, d.H)
	}
	n := d.W * d.H
	for i := 0; i < nw; i++ {
		d.Walls = append(d.Walls, r.stream(n))
		o := r.stream(n)
		if v < 7 {
			for j := range o {
				if int(o[j]&0xff) < len(orientV6) {
					o[j] = orientV6[o[j]&0xff]
				}
			}
		}
		d.Orients = append(d.Orients, o)
	}
	for i := 0; i < nf; i++ {
		d.Floors = append(d.Floors, r.stream(n))
	}
	_ = sub // shadow and substitution layers carry no walk collision for this proof
	return d, r.err
}

// Tile word fields (DS1): prop1 in bits 0..7 (0 = no tile), sequence bits 8..15, style bits 20..25.
func wordPresent(w uint32) bool { return w&0xff != 0 }
func wordSeq(w uint32) int      { return int(w>>8) & 0xff }
func wordStyle(w uint32) int    { return int(w>>20) & 0x3f }

// tileKey is what a DS1 word picks a DT1 tile by.
type tileKey struct{ Orient, Style, Seq int }

// dt1Tile is one DT1 block header: its key, rarity and 5x5 subtile flags (as stored).
type dt1Tile struct {
	Key      tileKey
	Rarity   int
	Animated bool // header +6 & 0x100: the key's frames are all placed on an Animate preset
	Flags    [25]byte
	File     string
}

func parseDT1(b []byte, name string) ([]dt1Tile, error) {
	if len(b) < 276 {
		return nil, errors.New("dt1 short")
	}
	le := binary.LittleEndian
	if le.Uint32(b) != 7 || le.Uint32(b[4:]) != 6 {
		return nil, fmt.Errorf("dt1 version %d.%d", le.Uint32(b), le.Uint32(b[4:]))
	}
	n, ptr := int(le.Uint32(b[268:])), int(le.Uint32(b[272:]))
	if n < 0 || ptr < 0 || ptr+96*n > len(b) {
		return nil, errors.New("dt1 bad block table")
	}
	out := make([]dt1Tile, n)
	for i := range out {
		h := b[ptr+96*i:]
		t := &out[i]
		t.Key = tileKey{Orient: int(int32(le.Uint32(h[20:]))), Style: int(int32(le.Uint32(h[24:]))), Seq: int(int32(le.Uint32(h[28:])))}
		t.Rarity = int(int32(le.Uint32(h[32:])))
		t.Animated = le.Uint16(h[6:])&0x100 != 0
		copy(t.Flags[:], h[40:65])
		t.File = name
	}
	return out, nil
}
