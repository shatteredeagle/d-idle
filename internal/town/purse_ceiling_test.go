package town

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Pins the arithmetic behind card malusgold (town.plan.malus-errand-gold RED 4/4, stash wanted >= 5000). At town.plan 3
// the purse keeps goldKeep(level) = level*100 + the visit's planned spend, so the most a settle can leave in the stash
// from the scenario's 8000 gold at clvl 22 is 8000 - 2200 - spend. The scenario floor of 5000 leaves 800 minus the
// spend for everything the hero buys or withdraws afterwards; any later visit that tops the purse up draws the stash
// down. Today's behaviour, not a verdict on the 5000 floor.
func TestStage3SettleCeilingMalusScenario(t *testing.T) {
	const gold, level, floor = 8000, 22, 5000
	for _, tc := range []struct{ spend, wantCeiling int }{{0, 5800}, {210, 5590}, {800, 5000}, {900, 4900}} {
		tune := env.DefaultTuning()
		tune.Town.Plan = 3
		tune.Town.BankFirst = 0
		tn := &Town{e: &env.Env{Tune: &tune}, purseSpend: tc.spend}
		got := gold - tn.goldKeep(level)
		if got != tc.wantCeiling {
			t.Errorf("spend %d: stash ceiling after the first settle %d, want %d", tc.spend, got, tc.wantCeiling)
		}
		if tc.spend > gold-level*100-floor && got >= floor {
			t.Errorf("spend %d: ceiling %d should already be under the %d floor", tc.spend, got, floor)
		}
	}
}
