package task

import (
	"testing"

	"d2lod-bot/internal/env"
)

// campaign.hireGoldAct2/3/5 default to the old literals; hireGold with the knob values equals the literal, with 0 too.
func TestHireGoldKnobsZeroDiff(t *testing.T) {
	c := env.DefaultCampaignTuning()
	for i, def := range []int{1000, 1500, 20000} {
		got := [3]int{c.HireGoldAct2, c.HireGoldAct3, c.HireGoldAct5}[i]
		if got != def {
			t.Fatalf("act %d default %d, want %d", i, got, def)
		}
		for _, w := range []World{{}, {MercHireGold: [3]int{c.HireGoldAct2, c.HireGoldAct3, c.HireGoldAct5}}} {
			if hireGold(w, i, def) != def {
				t.Errorf("act %d: hireGold %d, want %d", i, hireGold(w, i, def), def)
			}
		}
	}
}
