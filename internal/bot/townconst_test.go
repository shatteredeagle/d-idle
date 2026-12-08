package bot

import (
	"testing"

	"d2lod-bot/internal/env"
)

// The town knobs of H08 to H10 default to the old constants, and the sell-worth rules with the knob values equal the
// rules with the constants over the item counts that reach them (zero-diff proof).
func TestTownConstKnobsZeroDiff(t *testing.T) {
	d := env.DefaultTownTuning()
	if d.PotionTripMinGold != minPotionPrice || d.LeftBehindPackPct != leftBehindPackPct ||
		d.PovertyWalkMinItems != povertyWalkMinItems || d.PovertyPortalMinItems != povertyPortalMinItems {
		t.Fatalf("defaults %+v differ from the old constants", d)
	}
	for sell := 0; sell <= 30; sell++ {
		for _, tp := range []bool{false, true} {
			for _, min := range []int{0, 4, 8} {
				if povertySellOK(sell, tp, min, povertyWalkMinItems, povertyPortalMinItems) != povertySellOK(sell, tp, min, d.PovertyWalkMinItems, d.PovertyPortalMinItems) ||
					lowGoldSellOK(sell, tp, 3, min, povertyWalkMinItems, povertyPortalMinItems) != lowGoldSellOK(sell, tp, 3, min, d.PovertyWalkMinItems, d.PovertyPortalMinItems) {
					t.Errorf("sell %d tp %v min %d differs", sell, tp, min)
				}
			}
		}
	}
}
