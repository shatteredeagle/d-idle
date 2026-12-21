package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// TASK-74884: SoloLeveling buys the Tome of Town Portal before any potion (TownOverrides buyBook, buyPotions refuses
// without a tome).
func tomeVisit(t *testing.T, class d2.Class, gold int) (town.ChoreReport, *rig) {
	t.Helper()
	r := audit(t, gold, 6, false)
	r.W.Player.Class = class
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Scrolls: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%v gold %d: bought %v spent %d", class, gold, rep.Bought, rep.Spent)
	return rep, r
}

func TestTomeFirstBeforePotions(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		rep, _ := tomeVisit(t, cls, 520)
		if rep.Bought["Tome of Town Portal"] != 1 {
			t.Fatalf("%v: no tome with 520 gold: %v", cls, rep.Bought)
		}
		// the gold left after the tome still buys a portal scroll for it and potions
		if rep.Bought["Scroll of Town Portal"] == 0 || boughtLike(rep, "Healing") == 0 {
			t.Fatalf("%v: tome bought but nothing after it: %v", cls, rep.Bought)
		}
	}
}

// A hero that cannot pay a tome is not locked out of potions (SL would be).
func TestTomeFirstPoorStillBuysPotions(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		rep, _ := tomeVisit(t, cls, 120)
		if rep.Bought["Tome of Town Portal"] != 0 || boughtLike(rep, "Healing") == 0 {
			t.Fatalf("%v: poor hero bought %v", cls, rep.Bought)
		}
	}
}

// A hero that already owns a tome is unaffected.
func TestTomeFirstOwnedTome(t *testing.T) {
	r := audit(t, 520, 6, false)
	tome := r.W.Add("tbk", d2.ContInventory, 9, 3)
	r.W.Stats[tome.Addr] = d2.Stats{70: 2}
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Scrolls: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Bought["Tome of Town Portal"] != 0 {
		t.Fatalf("second tome: %v", rep.Bought)
	}
}
