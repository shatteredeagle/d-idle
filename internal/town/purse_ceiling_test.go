package town

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Pins the arithmetic behind cards malusgold and malusrow (town.plan.malus-errand-gold). At town.plan 3
// the purse keeps goldKeep(level) = level*100 + the visit's planned spend, so the most a settle can leave in the stash
// from the scenario's 8000 gold at clvl 22 is 8000 - 2200 - spend. The scenario's end-of-run stash floor is 1500
// (card malusrow; 5000 could not hold because later visits top the purse up and draw the stash down), which leaves at
// least 3000 of slack under every ceiling below. Today's behaviour.
func TestStage3SettleCeilingMalusScenario(t *testing.T) {
	const gold, level, floor = 8000, 22, 1500
	for _, tc := range []struct{ spend, wantCeiling int }{{0, 5800}, {210, 5590}, {800, 5000}, {900, 4900}} {
		tune := env.DefaultTuning()
		tune.Town.Plan = 3
		tune.Town.BankFirst = 0
		tn := &Town{e: &env.Env{Tune: &tune}, purseSpend: tc.spend}
		got := gold - tn.goldKeep(level)
		if got != tc.wantCeiling {
			t.Errorf("spend %d: stash ceiling after the first settle %d, want %d", tc.spend, got, tc.wantCeiling)
		}
		if got < floor+3000 {
			t.Errorf("spend %d: ceiling %d leaves under 3000 of slack over the %d floor", tc.spend, got, floor)
		}
	}
}
