package main

import (
	"strings"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// A fresh Sorceress defaults to the SoloLeveling Fire Ball table (owner decision A6 2026-12-24, card slsorcdefault; the atk table before, card sorcfireball 2026-12-04; the cold
// sorceress_normal30 was the default from sorcready2, 2026-11-10 to then), whose table names the fire combat profile; a fresh Paladin keeps paladin-normal30-v2 (sorcready had pinned the old v2 default).
func TestFreshSorceressDefaultsToFireBall(t *testing.T) {
	p := planForClass(d2.Sorceress, "", 1, nil)
	if p.Err != nil || p.LevelerBuild != "sololeveling_sorceress_leveling" || p.CombatBuild != combat.Build("fire") || p.Profile != "sorceress/fire" {
		t.Errorf("fresh sorceress %+v", p)
	}
	if p := planForClass(d2.Paladin, "", 1, nil); p.LevelerBuild != "paladin-normal30-v2" || p.Err != nil || p.Profile != "paladin" {
		t.Errorf("fresh paladin %+v", p)
	}
}

// A table written for another class is refused, and the error names both classes (two classes, both directions).
func TestPlanForClassRefusesAnotherClassesTable(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		table string
		owner string
	}{
		{d2.Paladin, "sorceress_normal30", "sorceress"},
		{d2.Sorceress, "paladin-normal30-v2", "paladin"},
	} {
		p := planForClass(c.class, c.table, 1, nil)
		if p.Err == nil || !strings.Contains(p.Err.Error(), c.class.String()) || !strings.Contains(p.Err.Error(), c.owner) || !strings.Contains(p.Err.Error(), c.table) {
			t.Errorf("%s on %s: %v", c.class, c.table, p.Err)
		}
	}
}
