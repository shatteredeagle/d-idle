package plandata_test

import (
	"testing"

	"d2lod-bot/internal/leveler"
)

// d2-sme EXP 2026-11-30 (not verified live): one more Frost Nova point at clvl 15 (1 at clvl 14, 2 from clvl 15) for the
// cold Sorceress that lost 100-190 life per visit at clvl 15-16; the point comes from Ice Blast, one point per level
// stays, and no Energy Shield.
func TestSorcNormal30ExtraFrostNova(t *testing.T) {
	b, err := leveler.LoadBuild(sorcNormal30, "")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]int{}
	for _, r := range b.Rows {
		n := 0
		for _, s := range r.Skills {
			have[s.Skill] += s.Points
			n += s.Points
			if s.Skill == "Energy Shield" {
				t.Errorf("clvl %d spends Energy Shield", r.Clvl)
			}
		}
		switch r.Clvl {
		case 14:
			if have["Frost Nova"] != 1 {
				t.Errorf("clvl 14: Frost Nova %d, want 1", have["Frost Nova"])
			}
		case 15, 16:
			if have["Frost Nova"] != 2 {
				t.Errorf("clvl %d: Frost Nova %d, want 2", r.Clvl, have["Frost Nova"])
			}
		}
		if r.Clvl > 5 && n != 1 {
			t.Errorf("clvl %d spends %d points", r.Clvl, n)
		}
	}
}
