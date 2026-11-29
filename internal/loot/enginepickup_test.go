package loot_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/town/sim"
)

// pickOutcome is what a PickUp call did, in words that do not depend on which side judged: each picked item with its
// action (keep or sell decides the room it may use), each skip with its reason (a tier or rule filter is "filtered"
// whatever the rule's name), and whether the pack was reported full.
func pickOutcome(rep loot.PickReport) string {
	var parts []string
	for _, p := range rep.Picked {
		parts = append(parts, fmt.Sprintf("pick %d %s", p.ID, p.Verdict.Action))
	}
	for _, s := range rep.Skipped {
		why := s.Why
		if strings.HasPrefix(why, "filtered:") {
			why = "filtered"
		}
		parts = append(parts, fmt.Sprintf("skip %d %s", s.ID, why))
	}
	slices.Sort(parts)
	return fmt.Sprintf("%s full=%v", strings.Join(parts, "; "), rep.Full)
}

// Stage 1 (the engine with the Starter preset decides the ground) must pick up, skip and report a full pack exactly as
// today's pickit in the cases the decision-level equality tests did not reach because they ignore the verdict's action
// and the filters after it: a nearly full pack, a quest item with no room, poor mode, recovery and the last cells a sell
// pickup may use. Two classes; every case runs on two fresh, identical worlds, one per side. The merge gate caught all
// of these on 2026-11-28 (TestPickUpGateNearlyFullPack and four more): fails if the adapter loses the sell action of a
// pickup rule, the quest floor's tier, the recovery poor line or a label's read identified flag.
func TestEnginePickUpEqualsTodayInThePackAndPoorPaths(t *testing.T) {
	type tc struct {
		name  string
		opts  loot.PickOpts
		rec   bool
		setup func(w *sim.World)
	}
	fullPack := func(w *sim.World) {
		for y := 0; y < 4; y++ {
			for x := 0; x < 10; x++ {
				w.Add("gcv", d2.ContInventory, x, y)
			}
		}
	}
	lastCells := func(w *sim.World) {
		dress(w)
		w.Player.Gold = 50
		for x := 0; x < 8; x++ {
			for y := 0; y < 4; y++ {
				w.Add("tsc", d2.ContInventory, x, y)
			}
		}
		w.AddGround("ssd", 2, 6021, 4931)
	}
	cases := []tc{
		{"nearly full pack, magic amulet", loot.PickOpts{Strictness: 0, StrictSet: true}, false, func(w *sim.World) {
			fillPack(w, 5)
			w.AddGround("amu", 4, 6022, 4930)
		}},
		{"roomy pack, magic amulet", loot.PickOpts{Strictness: 0, StrictSet: true}, false, func(w *sim.World) {
			fillPack(w, 20)
			w.AddGround("amu", 4, 6022, 4930)
		}},
		{"full pack, quest item", loot.PickOpts{}, false, func(w *sim.World) {
			fullPack(w)
			w.AddGround("msf", 2, 6022, 4930)
		}},
		{"poor, plain sword", loot.PickOpts{}, false, func(w *sim.World) {
			dress(w)
			w.Player.Gold = 0
			w.AddGround("ssd", 2, 6021, 4931)
		}},
		{"rich, plain sword", loot.PickOpts{}, false, func(w *sim.World) {
			dress(w)
			w.Player.Gold = 5000
			w.AddGround("ssd", 2, 6021, 4931)
		}},
		{"above the poor line, not recovering", loot.PickOpts{}, false, func(w *sim.World) {
			dress(w)
			w.Player.Gold = 400
			goldPile(w, w.Stats, 5)
			w.AddGround("ssd", 2, 6030, 4931)
		}},
		{"above the poor line, recovering", loot.PickOpts{}, true, func(w *sim.World) {
			dress(w)
			w.Player.Gold = 400
			goldPile(w, w.Stats, 5)
			w.AddGround("ssd", 2, 6030, 4931)
		}},
		{"last cells, not recovering", loot.PickOpts{}, false, lastCells},
		{"last cells, recovering", loot.PickOpts{}, true, lastCells},
	}
	run := func(cls d2.Class, c tc, stage int) string {
		l, r := newLooter(t)
		r.Env.Tune.Loot.RulesEngine = stage
		r.W.Player.Class = cls
		c.setup(r.W)
		l.SetRecovering(c.rec)
		rep, err := l.PickUp(context.Background(), c.opts)
		if err != nil {
			t.Fatalf("%v %s stage %d: %v", cls, c.name, stage, err)
		}
		return pickOutcome(rep)
	}
	for _, cls := range []d2.Class{d2.Sorceress, d2.Amazon} {
		for _, c := range cases {
			today, engine := run(cls, c, loot.StageOff), run(cls, c, loot.StageGround)
			if today != engine {
				t.Errorf("%v %s:\n today  %s\n engine %s", cls, c.name, today, engine)
			}
		}
	}
}
