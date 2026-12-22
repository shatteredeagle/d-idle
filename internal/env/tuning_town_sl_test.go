package env

import "testing"

// SoloLeveling town constants (TASK-75319; audit rows D4 and D9 or D10 of docs/probes/sololeveling-rowbyrow-*):
// HealHP/HealMP 99 and StashGold = charlvl * 100. RepairBelowPct stays 30 (the audit row only differs in the
// "repair every visit" shape, which has no number to copy).
func TestTownSoloLevelingDefaults(t *testing.T) {
	d := DefaultTownTuning()
	if d.HealBelowLifePct != 99 || d.HealBelowManaPct != 99 {
		t.Errorf("heal thresholds %d/%d, want 99/99", d.HealBelowLifePct, d.HealBelowManaPct)
	}
	if d.StashGoldBase != 0 || d.StashGoldPerLvl != 100 {
		t.Errorf("stash gold %d + %d/lvl, want 0 + 100/lvl", d.StashGoldBase, d.StashGoldPerLvl)
	}
	if d.RepairBelowPct != 30 {
		t.Errorf("repairBelowPct %d, want 30", d.RepairBelowPct)
	}
	// Two builds (levels) through the same data formula: charlvl*100 for a low and a mid level.
	for _, lvl := range []int{8, 24} {
		if got := d.StashGoldBase + lvl*d.StashGoldPerLvl; got != lvl*100 {
			t.Errorf("clvl %d keeps %d", lvl, got)
		}
	}
}
