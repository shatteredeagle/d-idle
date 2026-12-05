package d2

import (
	"encoding/binary"
	"testing"

	"d2lod-bot/internal/mem"
)

func TestRespecTokenOf(t *testing.T) {
	for _, c := range []struct {
		w    uint16
		want RespecToken
	}{
		{0, TokenClosed}, {0x2002, TokenOpen}, {0x2001, TokenUsed}, {0x8002, TokenUsed}, {0x2003, TokenUsed},
		{0x0001, TokenUsed}, {0x0002, TokenUnknown}, {0x2000, TokenUnknown},
	} {
		if got := RespecTokenOf(c.w); got != c.want {
			t.Errorf("word %#x: %v want %v", c.w, got, c.want)
		}
	}
}

func TestReadRespecTokenPerDifficulty(t *testing.T) {
	f := progressPage()
	// Normal used, Nightmare open, Hell untouched: only the ACTIVE difficulty's word counts.
	put := func(d int, w uint16) {
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], w)
		f.WriteAt(b[:], 0x500000+0x800+0x80*uint32(d)+2*QuestWordRespec)
	}
	put(0, 0x2001)
	put(1, 0x2002)
	r := New(f)
	for d, want := range []RespecToken{TokenUsed, TokenOpen, TokenClosed} {
		if got, err := r.ReadRespecToken(0x500000, d); err != nil || got != want {
			t.Errorf("diff %d: %v %v want %v", d, got, err, want)
		}
	}
	if got, err := r.ReadRespecToken(0x500000, 3); err == nil || got != TokenUnknown {
		t.Errorf("difficulty 3: %v %v", got, err)
	}
	if got, err := New(mem.NewFake()).ReadRespecToken(0x500000, 0); err == nil || got != TokenUnknown {
		t.Errorf("unmapped: %v %v", got, err)
	}
}

type probe struct{ present, ok bool }

func (p probe) RespecLine() (bool, bool) { return p.present, p.ok }

func TestResolveRespecToken(t *testing.T) {
	if got := ResolveRespecToken(TokenUsed, probe{true, true}); got != TokenUsed {
		t.Errorf("known word must win: %v", got)
	}
	for _, c := range []struct {
		p    RespecLineProbe
		want RespecToken
	}{
		{nil, TokenUnknown}, {probe{true, true}, TokenOpen}, {probe{false, true}, TokenClosed}, {probe{true, false}, TokenUnknown},
	} {
		if got := ResolveRespecToken(TokenUnknown, c.p); got != c.want {
			t.Errorf("probe %v: %v want %v", c.p, got, c.want)
		}
	}
}
