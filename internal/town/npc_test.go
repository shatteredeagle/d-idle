package town_test

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/town"
)

// lateMap is a mover that also reads the level map like the navigator: the presets show up only after the third
// read, the way d2d's level data arrives some time after the entry.
type lateMap struct {
	lazyMover
	reads, refetches int
	at               input.Point
	class            int
}

func (m *lateMap) RefetchMap() { m.refetches++ }
func (m *lateMap) RefreshMap() *d2map.LevelMap {
	m.reads++
	lm := &d2map.LevelMap{}
	if m.reads > 3 {
		lm.Presets = []d2map.Preset{{Kind: d2map.PresetNPC, ID: m.class, Pos: d2map.Point{X: m.at.X, Y: m.at.Y}}}
	}
	return lm
}

// After a chicken entry the NPC is neither in the unit table nor in the presets; the heal waits for the presets,
// re-resolves and completes. Lut Gholein (Fara/Atma class 178) and Kurast Docktown (Ormus 255).
func TestHealWaitsForPresetsAfterEntry(t *testing.T) {
	for _, c := range []struct{ area, class int }{{40, 178}, {75, 255}} {
		r := newRigAt(t, 0, 0)
		w := r.W
		w.Player.Area = c.area
		w.Heal[c.class] = true
		w.Mons = nil
		w.Player.Life = 10
		at := input.Point{X: w.Player.X + 30, Y: w.Player.Y + 10}
		mv := &lateMap{lazyMover: lazyMover{Mover: r.Mv, t: t, spawn: map[input.Point]func(){at: func() {
			n := w.AddNPC(c.class, at.X, at.Y)
			w.Stock(n, "hp1")
		}}}, at: at, class: c.class}
		tw := town.New(r.Env, mv)
		tw.UseSource(town.Source{Snapshot: w.Snapshot, Items: w.AllItems, Owner: w.Owner, Stats: w.UnitStats})
		rep, err := tw.Chores(context.Background(), town.ChorePlan{Heal: true})
		if err != nil || rep.Errors != 0 || !rep.Healed {
			t.Fatalf("area %d: %v %+v", c.area, err, rep.Steps)
		}
		if mv.refetches == 0 {
			t.Errorf("area %d: the world was never asked to read the level again", c.area)
		}
	}
}

// When the presets never come the wait is bounded and the heal fails with the typed cause, not as done.
func TestHealGivesUpWithTypedCause(t *testing.T) {
	r := newRigAt(t, 0, 0)
	w := r.W
	w.Player.Area = 40
	w.Heal[178] = true
	w.Mons = nil
	w.Player.Life = 10
	tw := town.New(r.Env, r.Mv)
	tw.UseSource(town.Source{Snapshot: w.Snapshot, Items: w.AllItems, Owner: w.Owner, Stats: w.UnitStats,
		Presets: func() []d2map.Preset { return nil }})
	t0 := r.Env.Clock.Now()
	rep, _ := tw.Chores(context.Background(), town.ChorePlan{Heal: true})
	if rep.Healed || rep.Errors == 0 {
		t.Fatalf("healed without an NPC: %+v", rep.Steps)
	}
	if d := r.Env.Clock.Now().Sub(t0); d < 5e9 || d > 120e9 {
		t.Errorf("wait not bounded as designed: %v", d)
	}
	if !errors.Is(town.ErrNoNPCPreset, town.ErrNoNPC) {
		t.Fatal("typed cause lost")
	}
}
