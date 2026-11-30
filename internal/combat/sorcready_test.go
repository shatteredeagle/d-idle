package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Only profiles that name a skill in "avoid" lose it; every early (clvl 1..12) band of the Sorceress has a spell
// the fresh character can cast, and the Paladin (a second class) is untouched.
func TestAvoidListIsPerProfile(t *testing.T) {
	all := func(string) bool { return true }
	for _, p := range Profiles() {
		if p.Class == "sorceress" { // TASK-1294: every Sorceress build avoids the two broken lightning skills
			if len(p.Avoid) != 2 {
				t.Errorf("lightning avoid %v", p.Avoid)
			}
			continue
		}
		if p.Class == "paladin" { // Sacrifice is a prerequisite only (aura2b)
			if len(p.Avoid) != 1 || p.Avoid[0] != "Sacrifice" {
				t.Errorf("%s/%s avoids %v", p.Class, p.Build, p.Avoid)
			}
			continue
		}
		if len(p.Avoid) != 0 {
			t.Errorf("%s/%s avoids %v", p.Class, p.Build, p.Avoid)
		}
	}
	sor := ProfileFor(d2.Sorceress, BuildLightning)
	for lvl := 1; lvl <= 12; lvl++ {
		if o := sor.AttackNames(lvl, func(n string) bool { return n == "Charged Bolt" }); len(o) == 0 || o[0] != "Charged Bolt" {
			t.Errorf("clvl %d: %v", lvl, o)
		}
	}
	if o := ProfileFor(d2.Paladin, BuildBlizzard).AttackNames(30, all); o[0] != "Blessed Hammer" {
		t.Errorf("paladin %v", o)
	}
}

// sorcstd (Option A, 2026-11-30): the cold profile leads with Charged Bolt until Blizzard has points and clvl 26, then
// Blizzard (Charged Bolt and Ice Bolt behind it), never ranks the broken lightning skills and never ranks the one-point
// Ice Blast and Glacial Spike the table buys as Blizzard prerequisites; the Paladin profile is unchanged.
func TestColdProfileBands(t *testing.T) {
	cold := ProfileFor(d2.Sorceress, Build("cold"))
	learned := func(names ...string) func(string) bool {
		return func(n string) bool {
			for _, x := range names {
				if x == n {
					return true
				}
			}
			return false
		}
	}
	have := learned("Charged Bolt", "Ice Bolt", "Ice Blast", "Glacial Spike", "Blizzard", "Lightning", "Chain Lightning")
	for lvl := 13; lvl <= 30; lvl++ {
		want := "Charged Bolt"
		if lvl >= 26 {
			want = "Blizzard"
		}
		o := cold.AttackNames(lvl, have)
		if len(o) == 0 || o[0] != want {
			t.Errorf("clvl %d: %v, want %s first", lvl, o, want)
		}
		for _, n := range o {
			if n == "Lightning" || n == "Chain Lightning" || n == "Ice Blast" || n == "Glacial Spike" {
				t.Errorf("clvl %d ranks %s", lvl, n)
			}
		}
	}
	if o := cold.AttackNames(8, learned("Charged Bolt")); len(o) == 0 || o[0] != "Charged Bolt" {
		t.Errorf("before Blizzard: %v", o)
	}
	if o := ProfileFor(d2.Paladin, BuildBlizzard).AttackNames(15, learned("Zeal")); o[0] != "Zeal" {
		t.Errorf("paladin %v", o)
	}
}
