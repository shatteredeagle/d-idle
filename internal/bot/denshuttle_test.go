package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// One drink inside the Den must not turn the farm target around (docs/denshuttle.md): the entry needs two belt
// potions, staying needs one. Both classes, same data.
func TestDenKitHasAGapBetweenEntryAndStay(t *testing.T) {
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range []struct {
			area, potions int
			short         bool
		}{
			{2, 1, true},              // outside with one potion: not enough to go in
			{2, 2, false},             // outside with two: may enter
			{areaDenOfEvil, 1, false}, // inside after a drink: stays
			{areaDenOfEvil, 0, true},  // inside with nothing: leaves
			{areaDenOfEvil, 2, false},
		} {
			g, _ := farmRig(t, 5, cl)
			ids := []uint32{}
			for i := 0; i < c.potions; i++ {
				ids = append(ids, uint32(701+i))
			}
			g.w.belt(ids...)
			g.w.set(func(w *world) { w.area = c.area })
			g.r.poll()
			if got := g.r.denKitShort(g.r.latest()); got != c.short {
				t.Errorf("%v area %d potions %d: short %v, want %v", cl, c.area, c.potions, got, c.short)
			}
		}
	}
}

// The order's target stays in the Den after the drink and only moves out when the belt is empty.
func TestGoldFarmStaysInTheDenAfterOneDrink(t *testing.T) {
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, c := farmRig(t, 5, cl)
		g.w.belt(701, 702)
		g.w.set(func(w *world) { w.area = areaDenOfEvil })
		g.r.poll()
		c.Start()
		if a, ok, _ := g.r.goldFarmTarget(g.r.latest()); !ok || a != areaDenOfEvil {
			t.Fatalf("%v with two potions: area %d ok %v, want the Den", cl, a, ok)
		}
		g.w.belt(701)
		g.r.poll()
		if a, ok, _ := g.r.goldFarmTarget(g.r.latest()); !ok || a != areaDenOfEvil {
			t.Errorf("%v after one drink: area %d ok %v, want the Den", cl, a, ok)
		}
		g.w.belt()
		g.r.poll()
		if a, ok, _ := g.r.goldFarmTarget(g.r.latest()); !ok || a == areaDenOfEvil {
			t.Errorf("%v with an empty belt: area %d ok %v, want a leave", cl, a, ok)
		}
	}
}

// Card hardknobs: the Den potion rule is the old literal pair at the default knobs (zero diff over area x potions x
// class) and the knobs move it: entry 0 / stay 0 lets a potion-less clvl 1 hero in (the SoloLeveling Den, H03).
func TestDenPotionKnobsDefaultsAndOverride(t *testing.T) {
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, area := range []int{2, areaDenOfEvil} {
			for potions := 0; potions <= 5; potions++ {
				for _, lvl := range []int{1, 5} {
					g, _ := farmRig(t, lvl, cl)
					ids := []uint32{}
					for i := 0; i < potions; i++ {
						ids = append(ids, uint32(701+i))
					}
					g.w.belt(ids...)
					g.w.set(func(w *world) { w.area = area })
					g.r.poll()
					s := g.r.latest()
					old := potions < 2
					if area == areaDenOfEvil {
						old = potions < 1
					}
					if got := g.r.denKitShort(s); got != old {
						t.Errorf("%v clvl %d area %d potions %d: default short %v, old rule %v", cl, lvl, area, potions, got, old)
					}
					c := &g.r.e.Tune.Campaign
					if c.DenPotionEntry != 2 || c.DenPotionStay != 1 || c.DenWaiverPotions != 2 || c.DenYieldGap != 1 || c.KitMinPotions != 3 {
						t.Fatalf("defaults moved: %+v", *c)
					}
					c.DenPotionEntry, c.DenPotionStay = 0, 0
					if g.r.denKitShort(s) {
						t.Errorf("%v clvl %d area %d potions %d: entry/stay 0 still short", cl, lvl, area, potions)
					}
				}
			}
		}
	}
}

// Card gatekn2: fullKitPotions 4 and minPotionPrice 30 are knobs at today's values (zero diff over class x potions),
// and the knobs move the rule.
func TestFullKitAndPotionPriceKnobs(t *testing.T) {
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for potions := 0; potions <= 6; potions++ {
			g, _ := farmRig(t, 5, cl)
			ids := []uint32{}
			for i := 0; i < potions; i++ {
				ids = append(ids, uint32(701+i))
			}
			g.w.belt(ids...)
			g.r.poll()
			s := g.r.latest()
			c := &g.r.e.Tune.Campaign
			if c.FullKitPotions != 4 || g.r.e.Tune.Resource.PotionTripMinGold != 30 || g.r.e.Tune.Resource.GearGateLevel != 5 {
				t.Fatalf("defaults moved: %d %d %d", c.FullKitPotions, g.r.e.Tune.Resource.PotionTripMinGold, g.r.e.Tune.Resource.GearGateLevel)
			}
			base := g.r.fullKit(s)
			c.FullKitPotions = 6
			if potions < 6 && g.r.fullKit(s) {
				t.Errorf("%v potions %d: fullKitPotions 6 still full", cl, potions)
			}
			c.FullKitPotions = 0
			if !g.r.fullKit(s) && base {
				t.Errorf("%v potions %d: fullKitPotions 0 lost a kit", cl, potions)
			}
		}
	}
}
