package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// Owner decision 2026-12-07: a pending quest reward never blocks a service chore. The town has no reward hold any more:
// Akara (the act 1 healer and potion seller, who owes the Cain report) heals a hero at 64% life and sells the belt
// refill, for two classes.
func TestAkaraHealsAndSellsWhateverRewardWaits(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		r := newRig(t)
		w := r.W
		dressed(w)
		w.Player.Class = class
		w.Player.Life = w.Player.MaxLife * 64 / 100
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Heal: true, Potions: true})
		if err != nil {
			t.Fatalf("%v: %v", class, err)
		}
		if !rep.Healed || w.Player.Life != w.Player.MaxLife {
			t.Fatalf("%v: not healed: %+v life %d", class, rep.Steps, w.Player.Life)
		}
		if count(w, d2.ContBelt) == 0 {
			t.Fatalf("%v: nothing bought at Akara: %v", class, rep.Bought)
		}
	}
}
