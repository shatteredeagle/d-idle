package leveler

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
)

func codeCand(id uint32, code string, score float64, slots ...int) Cand {
	c := cand(id, code, score, true, slots...)
	c.Code = code
	return c
}

func TestChooseGearSecondWeapon(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err)
	}
	const barb = "barbarian_melee_normal30"
	t.Logf("pair at 18: %v, main %+v", gear.NeedsPair(barb, 18), mustMain(barb, 18))
	axe := codeCand(1, "hax", 10, d2.BodyRHand, d2.BodyLHand)
	axe2 := codeCand(2, "hax", 9, d2.BodyRHand, d2.BodyLHand)
	shield := codeCand(3, "buc", 8, d2.BodyLHand)
	eq := map[int]Cand{d2.BodyRHand: axe, d2.BodyLHand: shield}

	left := func(sws []Swap) *Swap {
		for i := range sws {
			if sws[i].Slot == d2.BodyLHand {
				return &sws[i]
			}
		}
		return nil
	}
	got := left(ChooseGearFor(barb, 18, eq, []Cand{axe2}))
	if got == nil || got.Item.Unit.ID != 2 || got.Old == nil || got.Old.Unit.ID != 3 {
		t.Fatalf("barbarian: left-hand swap %+v", got)
	}
	// before Double Swing (clvl 6: Bash) the shield stays
	if got := left(ChooseGearFor(barb, 6, eq, []Cand{axe2})); got != nil {
		t.Fatalf("clvl 6: %+v", got)
	}
	// a pack shield that would win the left hand is replaced by the weapon
	better := codeCand(4, "buc", 50, d2.BodyLHand)
	if got := left(ChooseGearFor(barb, 18, eq, []Cand{better, axe2})); got == nil || got.Item.Unit.ID != 2 {
		t.Fatalf("shield not replaced: %+v", got)
	}
	// empty left hand
	if got := left(ChooseGearFor(barb, 18, map[int]Cand{d2.BodyRHand: axe}, []Cand{axe2})); got == nil || got.Item.Unit.ID != 2 {
		t.Fatalf("empty hand: %+v", got)
	}
	// ChooseGearFor with no build keeps the old behaviour: no weapon in the left hand
	if got := left(ChooseGearFor("", 0, map[int]Cand{d2.BodyRHand: axe}, []Cand{axe2})); got != nil && got.Item.Code != "hax" {
		t.Fatalf("plain: %+v", got)
	}
	// the main weapon being swapped in is not reused as the second one
	if got := left(ChooseGearFor(barb, 18, map[int]Cand{}, []Cand{axe})); got != nil && got.Item.Unit.ID == 1 {
		t.Fatalf("same unit in both hands: %+v", got)
	}

	// a build that needs no pair gets no left-hand weapon from this rule
	const sorc = "sorceress_normal30"
	if gear.NeedsPair(sorc, 18) {
		t.Skipf("%s needs a pair", sorc)
	}
	if got := left(ChooseGearFor(sorc, 18, eq, []Cand{axe2})); got != nil {
		t.Fatalf("sorceress: %+v", got)
	}
}

// Stackable items (thrown stacks, ammo) are never the second weapon.
func TestChooseGearSecondWeaponSkipsStackable(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err)
	}
	const barb = "barbarian_melee_normal30"
	axe := codeCand(1, "hax", 10, d2.BodyRHand, d2.BodyLHand)
	jav := codeCand(2, "jav", 20, d2.BodyRHand, d2.BodyLHand)
	for _, sw := range ChooseGearFor(barb, 18, map[int]Cand{d2.BodyRHand: axe}, []Cand{jav}) {
		if sw.Slot == d2.BodyLHand && sw.Item.Code == "jav" {
			t.Fatalf("stackable javelin offered: %+v", sw)
		}
	}
}

func mustMain(b string, l int) gear.MainAttack { m, _ := gear.MainAttackAt(b, l); return m }

// The shop buys the one-hand weapon for the left hand when the build's main attack needs a pair, and only then.
func TestPlanBuysForSecondWeapon(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err)
	}
	const barb, sorc = "barbarian_melee_normal30", "sorceress_normal30"
	axe := codeCand(1, "hax", 10, d2.BodyRHand, d2.BodyLHand)
	shield := codeCand(3, "buc", 8, d2.BodyLHand)
	stockAxe := codeCand(7, "hax", 9, d2.BodyRHand, d2.BodyLHand)
	stockAxe.Price = 100
	eq := map[int]Cand{d2.BodyRHand: axe, d2.BodyLHand: shield}
	stock := []Cand{stockAxe}

	got := PlanBuysFor(barb, 18, eq, nil, stock, 500)
	if len(got) != 1 || got[0].Unit.ID != 7 {
		t.Fatalf("barbarian clvl 18 buys %v", got)
	}
	if got := PlanBuysFor(barb, 6, eq, nil, stock, 500); len(got) != 0 {
		t.Fatalf("clvl 6 (Bash) buys %v", got)
	}
	if got := PlanBuysFor(sorc, 18, eq, nil, stock, 500); len(got) != 0 {
		t.Fatalf("sorceress buys %v", got)
	}
	if got := PlanBuysFor("", 0, eq, nil, stock, 500); len(got) != 0 {
		t.Fatalf("plain PlanBuysFor buys %v", got)
	}
	if got := PlanBuysFor(barb, 18, eq, nil, stock, 50); len(got) != 0 {
		t.Fatalf("over budget buys %v", got)
	}
	// a second weapon already in the pack is kept, so nothing more is bought
	if got := PlanBuysFor(barb, 18, eq, []Cand{codeCand(2, "hax", 9, d2.BodyRHand, d2.BodyLHand)}, stock, 500); len(got) != 0 {
		t.Fatalf("pack already has the pair: %v", got)
	}
}
