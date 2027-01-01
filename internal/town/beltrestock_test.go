package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// G1 attempt 3 (Barb 129547-9): a stuck NPC-menu flag failed the shop chore, the hero left town with gold and no
// portal scroll, and two such visits quieted the scroll trip. The shop is retried once and a failed shop is not a
// restock visit. Two classes: the fault is not class specific.
func TestFailedShopIsRetriedAndDoesNotQuietTheScrollTrip(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		for from := 2; from <= 4; from++ {
			r := emptySourceRig(t)
			r.W.Player.Class = class
			r.W.StuckFrom, r.W.StuckN = from, 1
			r.T.NotePortalEmpty()
			rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Scrolls: true})
			if err != nil {
				t.Fatalf("%v from=%d: %v", class, from, err)
			}
			if rep.Bought["Scroll of Town Portal"] == 0 {
				t.Fatalf("%v from=%d: left without a portal scroll: %+v %+v", class, from, rep.Bought, rep.Steps)
			}
		}
	}
}

func TestFailedShopVisitsDoNotQuietTheTrip(t *testing.T) {
	geartest.Need(t)
	r := emptySourceRig(t)
	for i := 0; i < 2; i++ {
		r.W.StuckFrom, r.W.StuckN = 1, 1000 // every close leaves the flag: the shop never runs
		r.T.NotePortalEmpty()
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Scrolls: true}); err == nil {
			t.Log("chores returned no error")
		}
		r.W.UI[d2.UINPCMenu] = 0
		r.W.StuckN = 0
	}
	r.T.NotePortalEmpty()
	s, _ := r.W.Snapshot()
	if ok, _ := r.T.NeedsTrip(s); !ok {
		t.Fatal("two visits whose shop never ran silenced the scroll trip")
	}
}
