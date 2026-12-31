package buildfile_test

import (
	"testing"

	"d2lod-bot/internal/agency"
	"d2lod-bot/internal/buildfile"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

// sorcatk: the opt-in Fire Ball table for the Andariel window is legal row by row, is selected only by name, and leaves
// the default (energy) table alone. Checked against two builds: the default and the atk table.
func TestSorceressAtkTableOptIn(t *testing.T) {
	atk, err := leveler.LoadBuild("sorceress_normal30_atk", "")
	if err != nil {
		t.Fatal(err)
	}
	def, err := leveler.LoadBuild(leveler.SorceressNormal30, "")
	if err != nil {
		t.Fatal(err)
	}
	if atk.Class != "sorceress" || atk.Combat != "fire" {
		t.Errorf("atk class %q combat %q", atk.Class, atk.Combat)
	}
	if def.Combat != "cold" {
		t.Errorf("default combat %q, want cold (unchanged)", def.Combat)
	}
	c, err := agency.LoadCaps()
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := plandata.FS.ReadFile("build-sorceress_normal30_atk.json")
	lb, err := leveler.ParseBuild(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range buildfile.CheckTable(lb, c.BuildRules()) {
		t.Errorf("%s", p)
	}

	fireBall := func(b *leveler.Build) int { // first clvl that spends a Fire Ball point, 0 when never
		for _, r := range b.Rows {
			for _, s := range r.Skills {
				if s.Skill == "Fire Ball" && s.Points > 0 {
					return r.Clvl
				}
			}
		}
		return 0
	}
	has := func(b *leveler.Build, skill string) bool {
		for _, r := range b.Rows {
			for _, s := range r.Skills {
				if s.Skill == skill {
					return true
				}
			}
		}
		return false
	}
	if got := fireBall(atk); got != 12 {
		t.Errorf("atk first Fire Ball point at clvl %d, want 12", got)
	}
	// Card sorcstatic (owner 2026-12-04): one Static Field point at clvl 6, no Frost Nova.
	sf := 0
	for _, r := range atk.Rows {
		for _, s := range r.Skills {
			if s.Skill == "Static Field" && sf == 0 {
				sf = r.Clvl
			}
		}
	}
	if sf != 6 {
		t.Errorf("atk first Static Field point at clvl %d, want 6", sf)
	}
	if has(atk, "Frost Nova") {
		t.Error("atk table buys Frost Nova")
	}
	if fireBall(def) != 0 || !has(def, "Static Field") {
		t.Error("default table changed: it must keep Static Field and have no Fire Ball")
	}

	// Since 2026-12-24 (card slsorcdefault) the atk table is no longer the fresh default (SoloLeveling is); it stays selectable by name.
	if n := leveler.SelectBuild("sorceress", 1, nil); n != leveler.SorceressSoloLeveling {
		t.Errorf("fresh sorceress build %q, want %s", n, leveler.SorceressSoloLeveling)
	}
}
