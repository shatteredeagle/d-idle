package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card sldrink: the Sorceress lightning profile (the SoloLeveling start build's combat profile) drinks at 75 / 65;
// a Paladin profile has no block and keeps the knobs. The mechanism is class-agnostic: any profile with the block gets it.
func TestDrinkRule(t *testing.T) {
	def := env.DefaultCombatTuning()
	sorc := ProfileFor(d2.Sorceress, "lightning").Drink
	if sorc == nil || sorc.LifePct != 75 || sorc.ManaPct != 65 {
		t.Fatalf("sorceress lightning drink rule %+v", sorc)
	}
	got := sorc.apply(def)
	if got.DrinkLifePct != 75 || got.DrinkManaPct != 65 || got.ChickenPct != def.ChickenPct {
		t.Fatalf("sorceress tuning %d/%d chicken %d", got.DrinkLifePct, got.DrinkManaPct, got.ChickenPct)
	}
	for _, c := range []struct {
		class d2.Class
		id    Build
	}{{d2.Paladin, "hammerdin"}, {d2.Sorceress, "cold"}, {d2.Barbarian, "frenzy"}} {
		pr := ProfileFor(c.class, c.id)
		if pr.Drink != nil || pr.Drink.apply(def) != def {
			t.Errorf("%v/%s must keep the knobs", c.class, c.id)
		}
	}
	other := &DrinkRule{LifePct: 70, Source: "U test"} // a second class with the same block
	if g := other.apply(def); g.DrinkLifePct != 70 || g.DrinkManaPct != def.DrinkManaPct {
		t.Fatalf("partial rule: %d/%d", g.DrinkLifePct, g.DrinkManaPct)
	}
	for _, c := range []struct {
		r    DrinkRule
		want string
	}{{DrinkRule{LifePct: 95, Source: "U"}, "out of range"}, {DrinkRule{ManaPct: 60}, "source tag"}} {
		if err := c.r.check(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: err %v, want %q", c.r, err, c.want)
		}
	}
}
