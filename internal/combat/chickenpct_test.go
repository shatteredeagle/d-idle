package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card chickenpct (owner Q15): the leave-the-game line follows SoloLeveling (LifeChicken 10 softcore, every class, no
// difficulty split) and lives in each profile's drink row. Two builds: Barbarian and Sorceress resolve their own row;
// an unknown class is an error, never the Sorceress; a row with chicken zero keeps the knob.
func TestChickenPctFromProfileData(t *testing.T) {
	base := env.DefaultCombatTuning()
	if base.ChickenPct != 25 || base.ChickenHellPct != 30 {
		t.Fatalf("knob defaults moved: %d/%d", base.ChickenPct, base.ChickenHellPct)
	}
	for _, c := range []struct {
		class d2.Class
		id    Build
	}{{d2.Barbarian, "frenzy"}, {d2.Sorceress, "lightning"}, {d2.Paladin, "hammerdin"}} {
		dl, err := ResolveDrink(c.class, c.id, base)
		if err != nil {
			t.Fatalf("%v/%s: %v", c.class, c.id, err)
		}
		if dl.Chicken != 10 || dl.ChickenHell != 10 {
			t.Errorf("%v/%s chicken %d/%d, want 10/10", c.class, c.id, dl.Chicken, dl.ChickenHell)
		}
	}
	for _, p := range Profiles() {
		if p.Drink == nil || p.Drink.ChickenPct != 10 || p.Drink.ChickenHellPct != 10 {
			t.Errorf("%s: drink row chicken %+v", p.ProfileID(), p.Drink)
		}
	}
	if _, err := ResolveDrink(d2.Class(250), "", base); err == nil {
		t.Error("unknown class resolved without an error")
	}
	if g := (&DrinkRule{LifePct: 70, Source: "U test"}).apply(base); g.ChickenPct != 25 {
		t.Errorf("row without chicken changed the knob: %d", g.ChickenPct)
	}
	if err := (&DrinkRule{ChickenPct: 70, Source: "U"}).check(); err == nil {
		t.Error("chicken 70 accepted")
	}
}
