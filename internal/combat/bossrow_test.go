package combat

import (
	"testing"

	"d2lod-bot/internal/env"
)

// A boss encounter row replaces ChickenPct for the fight (internal/boss/encounters.json): at 20 percent with a healing
// potion in the belt the fighter drinks instead of leaving the game, for a Paladin-sized and a Sorceress-sized life bar.
// With the shared line (25) the same input leaves. Mechanics of the decision only (V: pure Decide, no game).
func TestBossRowChickenLineKeepsTheFightForTwoBuilds(t *testing.T) {
	heal := Belt{}
	heal.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, h := range []struct {
		name string
		max  int
	}{{"paladin", 250}, {"sorceress", 170}} {
		in := func(chicken int) SafetyInput {
			tn := env.DefaultCombatTuning()
			tn.ChickenPct = chicken
			return SafetyInput{Life: h.max * 20 / 100, Max: h.max, Mana: 50, MMax: 100, Belt: heal, InFight: true,
				HasPortal: false, HealReady: true, ManaReady: true, RejuvReady: true, Tune: tn}
		}
		if got := Decide(in(25)); got != Chicken {
			t.Errorf("%s: shared line at 20%%: %v, want Chicken", h.name, got)
		}
		if got := Decide(in(10)); got != DrinkLife {
			t.Errorf("%s: boss line at 20%%: %v, want DrinkLife", h.name, got)
		}
		below := in(10)
		below.Life = h.max * 8 / 100
		if got := Decide(below); got != Chicken {
			t.Errorf("%s: under the boss line with no rejuvenation: %v, want Chicken (last resort)", h.name, got)
		}
	}
}
