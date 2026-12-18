package env

import "testing"

// SoloLeveling softcore UseRejuvHP is 40 (Paladin.SoloLeveling.js l.103); the default is class-free.
func TestRejuvDefaultSoloLevelingParity(t *testing.T) {
	d := DefaultCombatTuning()
	if d.DrinkRejuvPct != 40 || d.DrinkLifePct != 55 {
		t.Fatalf("rejuv %d drink %d, want 40 and 55", d.DrinkRejuvPct, d.DrinkLifePct)
	}
	if d.DrinkRejuvPct >= d.DrinkLifePct || d.DrinkRejuvPct <= d.ChickenPct {
		t.Errorf("rejuv line must sit between chicken %d and drink %d", d.ChickenPct, d.DrinkLifePct)
	}
}
