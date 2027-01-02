package main

import (
	"context"
	"reflect"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

type gearSnapReader struct {
	d2.StateReader
	s *d2.Snapshot
}

func (r gearSnapReader) Snapshot() (*d2.Snapshot, error) { return r.s, nil }

// bossGame.StartFields hands the snapshot to town.BossStartFields; nothing without the hook or a snapshot, no panic.
func TestBossGameStartFields(t *testing.T) {
	for _, kv := range [][]any{{"skills", "Fire Bolt:3"}, {"skills", "Bash:1+1"}} {
		snap := &d2.Snapshot{Player: &d2.Player{}}
		g := &bossGame{e: &env.Env{Read: gearSnapReader{s: snap}}, gearFields: func(s *d2.Snapshot) []any {
			if s != snap {
				t.Fatal("not the current snapshot")
			}
			return kv
		}}
		if got := g.StartFields(context.Background()); !reflect.DeepEqual(got, kv) {
			t.Errorf("got %v want %v", got, kv)
		}
	}
	if got := (&bossGame{e: &env.Env{Read: gearSnapReader{}}}).StartFields(context.Background()); got != nil {
		t.Errorf("no hook: %v", got)
	}
	g := &bossGame{e: &env.Env{Read: gearSnapReader{}}, gearFields: func(s *d2.Snapshot) []any { t.Fatal("called with a nil snapshot"); return nil }}
	if got := g.StartFields(context.Background()); got != nil {
		t.Errorf("nil snapshot: %v", got)
	}
}
