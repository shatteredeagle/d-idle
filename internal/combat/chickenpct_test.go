package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card chickenpct (owner Q15): the leave-the-game line follows SoloLeveling (LifeChicken 10 softcore, every class, no
// difficulty split) through the global knob defaults, with no per-class data. Two builds resolve it through the
// profile path; an unknown class is an error, never the Sorceress.
func TestChickenPctGlobalDefault(t *testing.T) {
	base := env.DefaultCombatTuning()
	if base.ChickenPct != 10 || base.ChickenHellPct != 10 {
		t.Fatalf("knob defaults %d/%d, want 10/10", base.ChickenPct, base.ChickenHellPct)
	}
	for _, c := range []struct {
		class d2.Class
		id    Build
	}{{d2.Barbarian, "frenzy"}, {d2.Sorceress, "lightning"}} {
		dl, err := ResolveDrink(c.class, c.id, base)
		if err != nil {
			t.Fatalf("%v/%s: %v", c.class, c.id, err)
		}
		if dl.Chicken != 10 || dl.ChickenHell != 10 {
			t.Errorf("%v/%s chicken %d/%d, want 10/10", c.class, c.id, dl.Chicken, dl.ChickenHell)
		}
	}
	if _, err := ResolveDrink(d2.Class(250), "", base); err == nil {
		t.Error("unknown class resolved without an error")
	}
}

// tuneChicken25 is the default tuning with the pre-chickenpct chicken lines (25 / 30): the fixtures of the safety tests
// are written around them, and those tests check the decision order, not the value.
func tuneChicken25() env.CombatTuning {
	t := env.DefaultCombatTuning()
	t.ChickenPct, t.ChickenHellPct = 25, 30
	return t
}
