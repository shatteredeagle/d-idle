package task_test

import (
	"testing"

	"d2lod-bot/internal/env"
	"d2lod-bot/internal/task"
)

// Card sleconkit (owner order 2026-12-17, SL alignment): a broke fresh hero at the end of the Den passes the Blood Raven
// gate and the (belt-trigger) road gate; the old numbers come back through the boss.br* knobs and refuse as before.
func TestSLKitBloodRavenBrokeHeroPasses(t *testing.T) {
	builds := []struct {
		name           string
		caster, brHigh bool
	}{{"sorceress", true, true}, {"paladin", false, false}}
	for _, b := range builds {
		w := task.World{Level: 6, Gold: 0, Caster: b.caster, BRHigh: b.brHigh, Difficulty: "normal"}
		g, _ := task.GateFor(task.QBurial)
		if why := g.NotReady(w); why != "" {
			t.Errorf("%s: broke fresh hero refused at Blood Raven: %q", b.name, why)
		}
		// the old values, restored through the knobs, refuse as before
		old := w
		old.BR = oldBR
		old.Level, old.HasTP = 12, true
		if why := g.NotReady(old); why == "" {
			t.Errorf("%s: the old Blood Raven kit must refuse a hero with no potions", b.name)
		}
		old.Potions, old.ManaPotions, old.TPKnown, old.TPCharges = 4, 4, true, 2
		if why := g.NotReady(old); why == "" {
			t.Errorf("%s: the old gold reserve must refuse a broke hero", b.name)
		}
	}
}

// The road gate: with the SL trigger (town.beltTrigger) a hero with a thin kit and no gold to buy more is let through.
func TestSLKitRoadBrokeHeroPasses(t *testing.T) {
	for _, caster := range []bool{true, false} {
		w := routeWorld(12, func(w *task.World) {
			w.HasMerc, w.Caster, w.Potions, w.ManaPotions, w.Gold = true, caster, 1, 0, 0
			w.BeltTrigger = true
		})
		if why := task.RouteKitWhy(w); why != "" {
			t.Errorf("caster %v: broke hero refused on the road: %q", caster, why)
		}
		w.BeltTrigger = false
		if why := task.RouteKitWhy(w); why == "" {
			t.Errorf("caster %v: the old count gate must still refuse", caster)
		}
	}
}

// The Sorceress safeguard (coordinator, owner go 2026-12-17; docs/research/blood-raven-sorc-2026-12-17.md): the class row
// lifts her Blood Raven floor to 10 and her mana potions to 3; the Paladin keeps the SL defaults (6, none). Data: env.brClassFloors.
func TestBloodRavenSorceressClassRow(t *testing.T) {
	g, _ := task.GateFor(task.QBurial)
	cases := []struct {
		class       string
		brHigh      bool
		level, mana int
		wantReady   bool
	}{
		{"Sorceress", true, 9, 3, false},
		{"Sorceress", true, 10, 2, false},
		{"Sorceress", true, 10, 3, true},
		{"Paladin", false, 6, 0, true},
		{"Druid", true, 6, 0, true},
	}
	for _, c := range cases {
		w := task.World{Level: c.level, Caster: true, BRHigh: c.brHigh, BRClass: c.class, ManaPotions: c.mana, Difficulty: "normal"}
		if got := g.NotReady(w) == ""; got != c.wantReady {
			t.Errorf("%s clvl %d mana %d: ready %v, want %v (%q)", c.class, c.level, c.mana, got, c.wantReady, g.NotReady(w))
		}
	}
	if _, err := env.BRClassFloorFor("Wizard"); err == nil {
		t.Error("unknown class must be an error")
	}
}
