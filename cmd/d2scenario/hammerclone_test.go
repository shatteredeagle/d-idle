package main

import (
	"strings"
	"testing"

	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

// paladinhammer2: the clone row selects the opt-in Hammerdin table (trigger.build), the table resolves, and the first
// level after the clone's clvl 20 spends a Blessed Hammer point, so a run that reaches clvl 21 must learn it.
func TestHammerdinCloneRowSelectsTheHammerTable(t *testing.T) {
	scs, err := loadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := findScenario(scs, "loadout.paladin-hammerdin-clone")
	if err != nil {
		t.Fatal(err)
	}
	if s.Trigger.Build != "paladin_hammerdin_guide" || s.Pre.FromSave != "pal-canary-clvl20" {
		t.Fatalf("build %q from_save %q", s.Trigger.Build, s.Pre.FromSave)
	}
	raw, err := plandata.FS.ReadFile("build-" + s.Trigger.Build + ".json")
	if err != nil {
		t.Fatalf("build %s does not resolve: %v", s.Trigger.Build, err)
	}
	b, err := leveler.ParseBuild(raw)
	if err != nil {
		t.Fatal(err)
	}
	hammerAt := 0
	for _, r := range b.Rows {
		for _, sk := range r.Skills {
			if sk.Skill == "Blessed Hammer" && sk.Points > 0 && r.Clvl > 20 && hammerAt == 0 {
				hammerAt = r.Clvl
			}
		}
	}
	if hammerAt != 21 {
		t.Errorf("first Blessed Hammer point after clvl 20 at clvl %d, want 21", hammerAt)
	}
	needBuild, needHammer := false, false
	for _, a := range s.Assert {
		needBuild = needBuild || strings.Contains(a.Pattern, "levelerBuild=paladin_hammerdin_guide")
		needHammer = needHammer || strings.Contains(a.Pattern, "last_skill=Blessed Hammer")
	}
	if !needBuild || !needHammer {
		t.Errorf("row lacks the build or the Blessed Hammer assertion (%v %v)", needBuild, needHammer)
	}
}
