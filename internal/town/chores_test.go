package town_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// repairgold (RG6186): the automatic repair leaves the gold of the portal scroll the hero does not carry; a hero with a
// scroll, or with gold for both, repairs as before. The reserve is resource KitTPGold (data), both classes.
func TestRepairLeavesTheScrollGold(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r, _ := gated(t, class, "")
		est, err := r.T.RepairEstimateForTest()
		if err != nil || est <= 0 {
			t.Fatalf("%v: estimate %d %v", class, est, err)
		}
		kit := r.Env.Tune.Resource.KitTPGold
		for _, c := range []struct {
			name   string
			scroll bool
			tome   bool // an empty tome (RG6186: tome true, tp 0)
			gold   int
			want   bool
		}{
			{"no scroll, gold short by one", false, false, est + kit - 1, false},
			{"no scroll, gold for both", false, false, est + kit, true},
			{"empty tome, gold short by one", false, true, est + kit - 1, false},
			{"empty tome, gold for both", false, true, est + kit, true},
			{"scroll in the pack, gold for the repair", true, false, est, true},
		} {
			r, _ := gated(t, class, "")
			for i := 0; i < len(r.W.Items); i++ {
				if b := r.W.Items[i]; b.Item.Where == d2.ContInventory && (countCode(r, "tsc")+countCode(r, "tbk") > 0) {
					// the rig's pack may hold a scroll or tome: the case sets it explicitly below
					r.W.Items = append(r.W.Items[:i], r.W.Items[i+1:]...)
					i--
				}
			}
			if c.scroll {
				r.W.Add("tsc", d2.ContInventory, 9, 3)
			}
			if c.tome {
				tome := r.W.Add("tbk", d2.ContInventory, 9, 3)
				r.W.Stats[tome.Addr] = d2.Stats{70: 0}
			}
			r.W.Player.Gold = c.gold
			rep, err := r.T.Chores(t.Context(), townPlan())
			if err != nil {
				t.Fatalf("%v %s: %v", class, c.name, err)
			}
			if rep.Repaired != c.want {
				t.Errorf("%v %s: repaired %v, want %v (gold %d, estimate %d)", class, c.name, rep.Repaired, c.want, c.gold, est)
			}
		}
	}
}

// Card tspilotlines: the supply visit line (cause=supply) exists only with town.classSupply 1, per class row.
func TestSupplyVisitLine(t *testing.T) {
	for _, c := range []struct {
		class       d2.Class
		gold        int
		tome        bool
		on, want    int
		wantBeltTrg string
	}{
		{d2.Barbarian, 88, false, 1, 1, "beltTrigger=false minHP=4"}, // row: count trip, no tome or 500 gold needed
		{d2.Barbarian, 88, false, 0, 0, ""},                          // knob off: no line
		{d2.Sorceress, 88, false, 1, 1, "minHP=2"},                   // no row: the global count rule, not the Barbarian's 4
	} {
		r, buf := healBeltRig(t, c.class, c.gold)
		r.Env.Tune.Town.ClassSupply = c.on
		if c.tome {
			r.W.Add("tbk", d2.ContInventory, 8, 3)
		}
		r.W.Player.Level = 18
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true}); err != nil {
			t.Fatal(err)
		}
		out := buf.String()
		n := strings.Count(out, "town: supply visit")
		if n != c.want || (n == 1 && (!strings.Contains(out, "cause=supply") || !strings.Contains(out, c.wantBeltTrg))) {
			t.Errorf("%v gold %d classSupply %d: %d lines, want %d (%s): %s", c.class, c.gold, c.on, n, c.want, c.wantBeltTrg, out)
		}
	}
}

// The hold line: a visit that ends with no healing potion (no gold) says so, with the life percentages; a visit that
// bought one writes none.
func TestSupplyHoldLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		for _, c := range []struct {
			gold int
			want int
		}{{0, 1}, {88, 0}} {
			r, buf := healBeltRig(t, class, c.gold)
			r.Env.Tune.Town.ClassSupply = 1
			r.W.Player.Life = r.W.Player.MaxLife * 55 / 100
			if _, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true}); err != nil {
				t.Fatal(err)
			}
			out := buf.String()
			if n := strings.Count(out, "town: leaving without healing potion"); n != c.want {
				t.Errorf("%v gold %d: %d hold lines, want %d: %s", class, c.gold, n, c.want, out)
			} else if n == 1 && !strings.Contains(out, "lowLife=true") {
				t.Errorf("%v: no lowLife=true in %s", class, out)
			}
		}
	}
}

// Card tpkit: a poor hero below the potionsFirst floor with no scroll held still gets its town portal scrolls from the
// boss stage kit (Antidotes > 0), up to TPScrollTarget (data, not a literal); the plain plan keeps the old order.
func TestStageKitBuysScrollsToTargetOnPoorHero(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := audit(t, 500, 3, false)
		r.Env.Tune.Town.TPTomeMinGold = 1 << 30
		r.Env.Tune.Resource.TripGoldFloor = 5000 // poor by the trip floor: the stage kit must still reach the target
		r.W.Player.Class = class
		want := r.Env.Tune.Town.TPScrollTarget
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Scrolls: true, Antidotes: 2})
		if err != nil {
			t.Fatal(err)
		}
		if got := rep.Bought["Scroll of Town Portal"]; got != want {
			t.Errorf("%v stage kit: %d scrolls bought, want %d (%v)", class, got, want, rep.Bought)
		}
	}
}
