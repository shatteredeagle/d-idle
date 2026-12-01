package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

func respecTestStore(t *testing.T, build string) *points.Store {
	t.Helper()
	st := points.NewStore("", "hero")
	if _, err := st.LockBuild(build, 26, time.Unix(1e9, 0)); err != nil {
		t.Fatal(err)
	}
	return st
}

var (
	respecTestLoad  = func(n string) (*leveler.Build, error) { return leveler.LoadBuild(n, "") }
	respecTestToken = func(int) (d2.RespecToken, error) { return d2.TokenOpen, nil }
)

// The Sorceress fire build has an enabled row: the deps are built and carry the not-live adapter.
func TestRespecWireSorceressBuildsDeps(t *testing.T) {
	d := buildRespecDeps(respecTestStore(t, "sorceress_fire_normal30"), respecTestLoad, respecTestToken, notLiveAkara{})
	if d == nil || d.Store == nil || d.Source == nil || d.Load == nil || d.Token == nil || d.Akara == nil || d.Ask == nil {
		t.Fatalf("deps incomplete: %+v", d)
	}
	b, err := d.Source()
	if err != nil || !hasRespecRow(b) {
		t.Fatalf("source: %v %v", b, err)
	}
	if err := d.Akara.GoToAkara(context.Background()); !errors.Is(err, errRespecNotLive) {
		t.Fatalf("GoToAkara = %v, want errRespecNotLive", err)
	}
}

// A build without a respec row (the second build), no locked build and a missing part all keep the wiring nil.
func TestRespecWireInert(t *testing.T) {
	if d := buildRespecDeps(respecTestStore(t, "paladin-normal30"), respecTestLoad, respecTestToken, notLiveAkara{}); d != nil {
		t.Fatalf("paladin got deps: %+v", d)
	}
	if d := buildRespecDeps(points.NewStore("", "hero"), respecTestLoad, respecTestToken, notLiveAkara{}); d != nil {
		t.Fatal("unlocked hero got deps")
	}
	st := respecTestStore(t, "sorceress_fire_normal30")
	if d := buildRespecDeps(st, respecTestLoad, respecTestToken, nil); d != nil {
		t.Fatal("missing adapter got deps")
	}
	if d := buildRespecDeps(st, respecTestLoad, nil, notLiveAkara{}); d != nil {
		t.Fatal("missing token reader got deps")
	}
}

// An unreadable word with no probe stays unknown (the chore reads that as closed); a readable word passes through.
func TestRespecTokenFuncUnknownIsClosed(t *testing.T) {
	fail := respecTokenFunc(func() (*d2.PlayerProgress, error) { return nil, errors.New("no game") }, nil)
	if tok, err := fail(0); tok != d2.TokenUnknown || err == nil {
		t.Fatalf("got %v %v", tok, err)
	}
	var p d2.PlayerProgress
	p.Quest[0][d2.QuestWordRespec] = 0x2002
	ok := respecTokenFunc(func() (*d2.PlayerProgress, error) { return &p, nil }, nil)
	if tok, err := ok(0); tok != d2.TokenOpen || err != nil {
		t.Fatalf("got %v %v", tok, err)
	}
}

func TestRespecAskRowOnce(t *testing.T) {
	respecAsks.rows = nil
	addRespecAsk("t", "d")
	addRespecAsk("t", "d")
	if len(respecAsks.rows) != 1 {
		t.Fatalf("rows %d", len(respecAsks.rows))
	}
	respecAsks.rows = nil
}
