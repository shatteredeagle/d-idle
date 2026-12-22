package town_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
	"d2lod-bot/internal/town/sim"
)

// BASICSAUDIT (docs/basics-audit.md): the SME's town scenarios of BACKLOG section 0, run through Town.Chores on the
// sim rig (a Sorceress, real item tables, sim vendor prices: a sale pays Cost/4). Where the current behaviour matches
// the SME the test says so; where it differs the test PINS the current behaviour and names the gap, so a fix flips the
// test on purpose. Gold values are the SME's; the rig, not the original game, supplies prices (UNVERIFIED on d2d).

// fullBelt fills the 4-slot belt to the Sorceress plan (two healing columns, two mana columns).
func fullBelt(w *sim.World) {
	w.Add("hp1", d2.ContBelt, 0, 0)
	w.Add("hp1", d2.ContBelt, 1, 0)
	w.Add("mp1", d2.ContBelt, 2, 0)
	w.Add("mp1", d2.ContBelt, 3, 0)
}

func townPlan() town.ChorePlan {
	return town.ChorePlan{Potions: true, Scrolls: true, Sell: true, Identify: true, Stash: true, Gold: true, Repair: true}
}

func audit(t *testing.T, gold, clvl int, belt bool) *rig {
	t.Helper()
	geartest.Need(t)
	r := newRig(t)
	dressed(r.W)
	r.W.Player.Gold, r.W.Player.Level = gold, clvl
	if belt {
		fullBelt(r.W)
	}
	return r
}

func run(t *testing.T, r *rig) town.ChoreReport {
	t.Helper()
	rep, err := r.T.Chores(context.Background(), townPlan())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("bought %v spent %d sold %d gold %d -> %d %+v", rep.Bought, rep.Spent, rep.Sold, rep.GoldBefore, rep.GoldAfter, rep.Steps)
	return rep
}

func addMagic(r *rig, code string, x, y int) {
	r.W.Add(code, d2.ContInventory, x, y)
	r.W.Items[len(r.W.Items)-1].Item.Quality = 4
}

// S1 agrees with the SME: gold 50, empty belt: one healing potion, no scroll, no tome.
func TestAuditS1PoorBuysOnePotion(t *testing.T) {
	r := audit(t, 50, 1, false)
	rep := run(t, r)
	if rep.Bought["Minor Healing Potion"] != 1 || len(rep.Bought) != 1 || rep.GoldAfter != 20 {
		t.Fatalf("bought %v gold %d", rep.Bought, rep.GoldAfter)
	}
}

// S2 (gap G1 closed by BASICSFIX, flipped on purpose): with a scroll and a full belt nothing is bought and 120 gold are
// kept; before, IDScrollTarget 2 bought an identify scroll (idScrollNeed 0 restores that).
func TestAuditS2ScrollHeldBeltFullBuysNothing(t *testing.T) {
	r := audit(t, 120, 1, true)
	r.W.Add("tsc", d2.ContInventory, 9, 3)
	rep := run(t, r)
	if len(rep.Bought) != 0 || rep.GoldAfter != 120 {
		t.Fatalf("bought %v gold %d (SME: nothing bought, 120 kept)", rep.Bought, rep.GoldAfter)
	}
}

// S3 (gap G1 closed by BASICSFIX, flipped on purpose): gold 300, no scroll, clvl 9: one portal scroll and no identify
// scroll, 200 kept (the SME wants at least 150).
func TestAuditS3OneScrollOnly(t *testing.T) {
	r := audit(t, 300, 9, true)
	rep := run(t, r)
	if rep.Bought["Scroll of Town Portal"] != 1 || rep.Bought["Scroll of Identify"] != 0 || rep.GoldAfter != 200 {
		t.Fatalf("bought %v gold %d (SME: 1 scroll, keep 150)", rep.Bought, rep.GoldAfter)
	}
}

// S5 partly agrees: one visit sells all seven items and the portal scroll count is unchanged; an identify scroll is
// bought with the proceeds (gap G1).
func TestAuditS5OneVisitSellsAllScrollCountUnchanged(t *testing.T) {
	r := audit(t, 30, 1, true)
	r.W.Add("tsc", d2.ContInventory, 9, 3)
	for i := 0; i < 7; i++ {
		addMagic(r, "ssd", i, 0)
	}
	rep := run(t, r)
	if rep.Sold != 7 || countCode(r, "tsc") != 1 || rep.Bought["Scroll of Town Portal"] != 0 {
		t.Fatalf("sold %d tsc %d bought %v", rep.Sold, countCode(r, "tsc"), rep.Bought)
	}
}

// S6 (gap G7 closed by M1LOOT, flipped on purpose; decision D4): a rune, a charm with life and the better gems are held
// (stash), chipped and flawed gems are sold while no Horadric Cube is held, a plain identified charm is sold.
func TestAuditS6RuneCharmAndGems(t *testing.T) {
	r := audit(t, 30, 1, true)
	r.W.Add("r07", d2.ContInventory, 3, 0)
	r.W.Add("gzv", d2.ContInventory, 4, 0)
	r.W.Add("gsv", d2.ContInventory, 5, 0)
	r.W.Add("gcv", d2.ContInventory, 6, 0)
	r.W.Add("gfv", d2.ContInventory, 7, 0)
	life := r.W.Add("cm1", d2.ContInventory, 0, 1)
	r.W.Items[len(r.W.Items)-1].Item.Quality = 4
	r.W.Stats[life.Addr] = d2.Stats{7: 20 << 8}
	plain := r.W.Add("cm1", d2.ContInventory, 1, 1)
	r.W.Items[len(r.W.Items)-1].Item.Quality = 4
	r.W.Stats[plain.Addr] = d2.Stats{21: 3}
	rep := run(t, r)
	if rep.Sold != 3 || count(r.W, d2.ContStash) != 4 {
		t.Fatalf("sold %d stash %d (want chipped, flawed and the plain charm sold; rune, 2 gems and the life charm kept)", rep.Sold, count(r.W, d2.ContStash))
	}
}

// S7 (gap G1 closed by BASICSFIX, flipped on purpose): an unidentified plain magic ring is sold as it is and no identify
// scroll is bought (idScrollNeed 0 restores the old identify-then-sell).
func TestAuditS7UnidentifiedRingIsSoldAsIs(t *testing.T) {
	r := audit(t, 200, 1, true)
	addMagic(r, "rin", 0, 0)
	r.W.Items[len(r.W.Items)-1].Item.Flags = 0
	rep := run(t, r)
	if rep.Identified != 0 || rep.Sold != 1 || rep.Bought["Scroll of Identify"] != 0 {
		t.Fatalf("identified %d sold %d bought %v", rep.Identified, rep.Sold, rep.Bought)
	}
}

// S8 and S9 agree: durability 28 percent with 200 gold is repaired in the same visit, 90 percent is left alone.
func TestAuditS8S9RepairThreshold(t *testing.T) {
	for _, c := range []struct {
		pct      int32
		repaired bool
	}{{28, true}, {90, false}} {
		r := audit(t, 200, 1, true)
		r.W.RepairBtn = town.RepairAll // the sim's default button is elsewhere
		for _, u := range r.W.Items {
			if u.Item.Where == d2.ContEquipment {
				r.W.Stats[u.Addr] = d2.Stats{72: c.pct, 73: 100}
			}
		}
		rep := run(t, r)
		if rep.Repaired != c.repaired {
			t.Errorf("durability %d%%: repaired %v, want %v", c.pct, rep.Repaired, c.repaired)
		}
	}
}

// S11 (gap G6 closed by BASICSFIX, flipped on purpose): the surplus above the keep line (charlvl x 100 = 500 at
// clvl 5, SoloLeveling) is banked BEFORE the shop: 1000 banked (was 40), the shop spends from the 500 left.
func TestAuditS11KeepLineAtClvl5(t *testing.T) {
	r := audit(t, 1500, 5, true)
	rep := run(t, r)
	if r.W.Player.StashGold != 1000 {
		t.Fatalf("gold %d bank %d bought %v", rep.GoldAfter, r.W.Player.StashGold, rep.Bought)
	}
}

// S12 agrees: a spare healing potion in the pack goes to a free belt slot before leaving town, nothing is bought.
func TestAuditS12SpareGoesToTheBelt(t *testing.T) {
	r := audit(t, 50, 1, false)
	r.W.Add("hp1", d2.ContBelt, 0, 0)
	r.W.Add("mp1", d2.ContBelt, 2, 0)
	r.W.Add("hp1", d2.ContInventory, 0, 0)
	rep := run(t, r)
	if count(r.W, d2.ContBelt) != 3 || countCode(r, "hp1") != 0 || rep.Bought["Minor Healing Potion"] != 0 {
		t.Fatalf("belt %d pack hp %d bought %v", count(r.W, d2.ContBelt), countCode(r, "hp1"), rep.Bought)
	}
}

// S10 (gap G4 closed by BASICSFIX, flipped on purpose): a repair that does not confirm is attempted once; the next
// visit does not retry until durability changed or gold grew (repairLatch 0 restores the retry on every visit).
func TestAuditS10FailedRepairIsLatched(t *testing.T) {
	r := audit(t, 190, 1, true)            // 190 is the kit floor, so the bank step deposits nothing; the sim button is not at town.RepairAll: the click changes nothing, as a failed repair
	r.W.Add("tsc", d2.ContInventory, 9, 3) // a held scroll: the D3 order would otherwise buy one at gold 200
	for _, u := range r.W.Items {
		if u.Item.Where == d2.ContEquipment {
			r.W.Stats[u.Addr] = d2.Stats{72: 28, 73: 100}
		}
	}
	for visit := 1; visit <= 3; visit++ {
		if visit == 3 {
			r.W.Player.Gold += 100 // gold grew by futileGoldStep: one more try
		}
		rep := run(t, r)
		tried := false
		for _, st := range rep.Steps {
			if st.Name == "repair" && st.Ran && st.Err != "" {
				tried = true
			}
		}
		if tried != (visit != 2) {
			t.Fatalf("visit %d: repair attempted %v: %+v", visit, tried, rep.Steps)
		}
	}
}

// D3 (user decision 2026-10-31, replaces BASICSFIX's "scroll at clvl >= 4 with 100 left"): at gold 100 to 190 with an
// empty belt and no scroll, potions come first (up to 3) and the scroll only when the gold left covers it plus 2
// potions. The sim sells a healing potion for 75, so the rule needs 250 left after the kit potions.
func TestAuditPurchaseOrder(t *testing.T) {
	for _, c := range []struct {
		name       string
		gold, clvl int
		wantScroll bool
	}{
		{"gold 100 buys potions, no scroll", 100, 4, false},
		{"gold 190 clvl 4 buys potions, scroll skipped", 190, 4, false},
		{"gold 190 clvl 1: no level rule either", 190, 1, false},
		{"rich enough buys both", 900, 1, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := audit(t, c.gold, c.clvl, false)
			r.Env.Tune.Town.BankFirst = 0 // the keep line would bank the surplus at clvl 1
			rep := run(t, r)
			hp := 0
			for k, n := range rep.Bought {
				if strings.Contains(k, "Healing") {
					hp += n
				}
			}
			if got := rep.Bought["Scroll of Town Portal"] > 0; got != c.wantScroll || hp == 0 || hp > 3 {
				t.Fatalf("bought %v gold %d", rep.Bought, rep.GoldAfter)
			}
		})
	}
}

// The old rule comes back with tpScrollPotions 0 (and tpFirstLevel 4): at gold 150 and clvl 4 the trip reason is on.
func TestAuditPurchaseOrderOldRuleKnobs(t *testing.T) {
	for _, c := range []struct {
		potions int
		want    bool
	}{{2, false}, {0, true}} {
		r := audit(t, 150, 4, false)
		r.Env.Tune.Town.TPScrollPotions, r.Env.Tune.Town.TPFirstLevel = c.potions, 4
		for i := 0; i < 3; i++ {
			r.W.Add("hp1", d2.ContBelt, i, 0)
		}
		r.W.Add("mp1", d2.ContBelt, 3, 0)
		s, _ := r.W.Snapshot()
		ok, why := r.T.NeedsTrip(s)
		if got := ok && why == "no town portal scroll"; got != c.want {
			t.Fatalf("tpScrollPotions %d: trip %v %q", c.potions, ok, why)
		}
	}
}

// A charm the player carries (the keep mark) stays in the pack through the whole visit: the t-charms stash chore, the
// valuables insurance and the sell chore all leave it, for a caster and a melee class.
func TestCarriedCharmStaysInThePack(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := audit(t, 30, 1, true)
		r.W.Player.Class = cls
		life := r.W.Add("cm1", d2.ContInventory, 0, 1)
		r.W.Items[len(r.W.Items)-1].Item.Quality = 4
		r.W.Stats[life.Addr] = d2.Stats{7: 20 << 8}
		plain := r.W.Add("cm1", d2.ContInventory, 1, 1)
		r.W.Items[len(r.W.Items)-1].Item.Quality = 4
		r.W.Stats[plain.Addr] = d2.Stats{21: 3}
		r.T.SetItemMarks(fakeMarks{life.ID: "keep", plain.ID: "keep"})
		rep := run(t, r)
		if rep.Sold != 0 || rep.Stashed != 0 || count(r.W, d2.ContStash) != 0 || countIn(r, "cm1", d2.ContInventory) != 2 {
			t.Fatalf("%v: sold %d stashed %d stash %d pack %d", cls, rep.Sold, rep.Stashed, count(r.W, d2.ContStash), countIn(r, "cm1", d2.ContInventory))
		}
	}
}
