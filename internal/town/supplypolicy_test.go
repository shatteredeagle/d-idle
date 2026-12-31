package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/town"
)

// town.classSupply 0 changes nothing for any class; 1 applies the row to Barbarian, Amazon and Necromancer only.
func TestSupplyPolicy(t *testing.T) {
	for _, c := range []struct {
		class  d2.Class
		on     bool
		wantBT bool
		wantHP int
	}{
		{d2.Barbarian, false, true, 2},
		{d2.Barbarian, true, false, 4},
		{d2.Amazon, true, false, 4},
		{d2.Necromancer, true, false, 4},
		{d2.Sorceress, true, true, 2},
		{d2.Paladin, true, true, 2},
		{d2.Paladin, false, true, 2},
	} {
		tn := env.DefaultTownTuning()
		if c.on {
			tn.ClassSupply = 1
		}
		bt, hp := town.SupplyPolicy(&tn, c.class)
		if bt != c.wantBT || hp != c.wantHP {
			t.Errorf("%v on=%v: got beltTrigger %v hp %d, want %v %d", c.class, c.on, bt, hp, c.wantBT, c.wantHP)
		}
	}
}

// Through NeedsTrip: a Barbarian with 3 healing potions trips on the count only with the knob on; a Sorceress never does.
func TestClassSupplyTrip(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		on    int
		want  bool
	}{
		{d2.Barbarian, 0, false}, {d2.Barbarian, 1, true}, {d2.Sorceress, 0, false}, {d2.Sorceress, 1, false},
	} {
		r, _ := healBeltRig(t, c.class, 900)
		for i := 0; i < 3; i++ {
			r.W.Add("hp1", d2.ContBelt, 4+i, 0)
		}
		r.Env.Tune.Town.ClassSupply = c.on
		r.W.Add("tbk", d2.ContInventory, 8, 3)
		s, _ := r.W.Snapshot()
		_, why := r.T.NeedsTrip(s)
		if got := why == "low on healing potions"; got != c.want {
			t.Errorf("%v on=%d: why %q, want count trip %v", c.class, c.on, why, c.want)
		}
	}
}

// potionsFirstGold: a Barbarian under the floor with town.classSupply 1 stops at the one scroll it carries (healBeltRig); with the knob 0, or for
// a Sorceress (no row field), the scroll target is today's.
func TestPotionsFirstGoldScrolls(t *testing.T) {
	for _, c := range []struct {
		class   d2.Class
		on      int
		oneOnly bool
	}{
		{d2.Barbarian, 0, false}, {d2.Barbarian, 1, true}, {d2.Sorceress, 1, false}, {d2.Sorceress, 0, false},
	} {
		r, _ := healBeltRig(t, c.class, 280)
		r.Env.Tune.Resource.TripGoldFloor = 0
		r.Env.Tune.Town.ClassSupply = c.on
		r.Env.Tune.Town.TPScrollTarget, r.Env.Tune.Town.MinGoldReserve = 4, 0
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Scrolls: true})
		if err != nil {
			t.Fatal(err)
		}
		n := boughtLike(rep, "Town Portal")
		if c.oneOnly && n != 0 || !c.oneOnly && n < 2 {
			t.Errorf("%v classSupply=%d: bought %d portal scrolls (%v), oneOnly=%v", c.class, c.on, n, rep.Bought, c.oneOnly)
		}
	}
}

// town.potionsFirst enables the purse rule alone (classSupply 0); the Barbarian row is 700, the Sorceress has none.
func TestPotionsFirstKnobAlone(t *testing.T) {
	for _, c := range []struct {
		class   d2.Class
		gold    int
		pf      int
		oneOnly bool
	}{
		{d2.Barbarian, 600, 1, true}, {d2.Barbarian, 800, 1, false}, {d2.Barbarian, 600, 0, false},
		{d2.Sorceress, 600, 1, false},
	} {
		r, _ := healBeltRig(t, c.class, c.gold)
		r.Env.Tune.Resource.TripGoldFloor = 0
		r.Env.Tune.Town.ClassSupply, r.Env.Tune.Town.PotionsFirst = 0, c.pf
		r.Env.Tune.Town.TPScrollTarget, r.Env.Tune.Town.MinGoldReserve = 4, 0
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Scrolls: true})
		if err != nil {
			t.Fatal(err)
		}
		n := boughtLike(rep, "Town Portal")
		if c.oneOnly && n > 1 || !c.oneOnly && n < 2 {
			t.Errorf("%v gold %d potionsFirst=%d: bought %d portal scrolls, oneOnly=%v", c.class, c.gold, c.pf, n, c.oneOnly)
		}
	}
}

func TestPotionsFirstGoldRows(t *testing.T) {
	tn := &env.TownTuning{}
	if got := town.PotionsFirstGold(tn, d2.Barbarian); got != 0 {
		t.Errorf("both knobs 0: %d", got)
	}
	tn.PotionsFirst = 1
	if got := town.PotionsFirstGold(tn, d2.Barbarian); got != 700 {
		t.Errorf("Barbarian row: %d", got)
	}
	if got := town.PotionsFirstGold(tn, d2.Sorceress); got != 0 {
		t.Errorf("Sorceress row: %d", got)
	}
}
