package main

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2/fake"
	"d2lod-bot/internal/mem"
)

func world() *fake.Reader {
	st := d2.Stats{d2.StatLife: 8000 << 8, d2.StatMaxLife: 8000 << 8, 74: -64}
	pl := &d2.Player{ID: 1, Stats: st, X: 100, Y: 200, Mode: 1}
	pl.States[0] = 1 << d2.StatePoison
	return &fake.Reader{Snap: &d2.Snapshot{
		State:  d2.StateInGame,
		Player: pl,
		Monsters: []d2.Unit{
			{Class: 5, ID: 7, Mode: 1},
			{Class: andarielClass, ID: 9, Mode: 7, X: 130, Y: 200, Monster: &d2.MonsterInfo{Life: 900, MaxLife: 1024}},
		},
		Missiles: []d2.Unit{{Class: 100, ID: 11, OwnerID: 9, OwnerType: 1, X: 120, Y: 200}},
	}}
}

func TestGameSamplerReadsHeroAndAndariel(t *testing.T) {
	src := mem.NewFake()
	src.Put(0x500000, []byte{25, 0, 0, 0})
	g := &GameSampler{R: world(), Frame: FrameAt(src, 0x500000)}
	s, err := g.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.Frame != 25 || s.HLife != 8000<<8 || s.Poi != 1 || s.Stats["74"] != -64 {
		t.Fatalf("hero/frame wrong: %+v", s)
	}
	if s.Andy == nil || s.Andy.ID != 9 || s.Andy.Mode != "SC" || s.Andy.Life != 900 {
		t.Fatalf("andy: %+v", s.Andy)
	}
	if len(s.Miss) != 1 || s.Miss[0].Class != 100 || s.Miss[0].Owner != 9 {
		t.Fatalf("missiles %+v", s.Miss)
	}
}

func TestGameSamplerNoCounterNoAndariel(t *testing.T) {
	w := world()
	w.Snap.Monsters = nil
	g := &GameSampler{R: w}
	s, err := g.Next(context.Background())
	if err != nil || s.Frame != -1 || s.Andy != nil {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestModeName(t *testing.T) {
	if ModeName(4) != "A1" || ModeName(7) != "SC" || ModeName(99) != "M99" {
		t.Fatal("mode names")
	}
}
