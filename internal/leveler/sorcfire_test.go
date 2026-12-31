package leveler

import "testing"

// SORC2: the second Sorceress build is selectable by name, lands its skill points as planned at clvl 30 and changes no default.
func TestSorceressFireBuildSelectableAndDefaultsUnchanged(t *testing.T) {
	lb, err := LoadBuild("sorceress_fire_normal30", "")
	if err != nil {
		t.Fatal(err)
	}
	if lb.Class != "sorceress" || lb.Combat != "fire" {
		t.Fatalf("class %q combat %q", lb.Class, lb.Combat)
	}
	got := map[string]int{}
	for _, r := range lb.Rows {
		if r.Clvl > 30 {
			t.Fatalf("row clvl %d past 30", r.Clvl)
		}
		for _, s := range r.Skills {
			got[s.Skill] += s.Points
		}
	}
	want := map[string]int{"Fire Bolt": 10, "Frozen Armor": 1, "Warmth": 1, "Telekinesis": 1, "Teleport": 1, "Fire Ball": 18, "Fire Mastery": 1}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %d points at clvl 30, want %d", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("skills %v, want exactly %v", got, want)
	}
	// Defaults: nothing selects the new table unless named.
	if n := DefaultBuildName("sorceress"); n != "fallback" {
		t.Errorf("default sorceress build %q, want fallback", n)
	}
	if n := SelectBuild("sorceress", 1, nil); n != SorceressSoloLeveling {
		t.Errorf("fresh sorceress build %q, want %s", n, SorceressSoloLeveling)
	}
	// Paladin: the selector registration changed nothing for a second class.
	if n := DefaultBuildName("paladin"); n != "paladin-normal30" {
		t.Errorf("default paladin build %q", n)
	}
	if n := ResolveBuild("sorceress_fire_normal30", "sorceress"); n != "sorceress_fire_normal30" {
		t.Errorf("explicit selector resolved to %q", n)
	}
}

// Card slsorcdefault (owner decision A6, 2026-12-24): the fresh Sorceress runs the SoloLeveling Fire Ball table; a hero
// already on the earlier atk table keeps it, one on the SoloLeveling table (it owns Warmth) or on the legacy Charged
// Bolt table stays where it is. The Paladin's selection does not move (second class).
func TestFreshSorceressIsSoloLevelingAndHeroesKeepTheirTable(t *testing.T) {
	for _, c := range []struct {
		class string
		lvl   int
		owned map[string]int
		want  string
	}{
		{"sorceress", 1, nil, SorceressSoloLeveling},
		{"sorceress", 3, map[string]int{"Fire Bolt": 2}, SorceressSoloLeveling}, // before the table's first distinguishing row has had a level to be spent
		{"sorceress", 12, map[string]int{"Fire Bolt": 10, "Static Field": 1}, SorceressFireBall},
		{"sorceress", 26, map[string]int{"Fire Bolt": 10, "Static Field": 1, "Fire Ball": 12, "Telekinesis": 1, "Teleport": 1, "Frozen Armor": 1}, SorceressFireBall},
		{"sorceress", 12, map[string]int{"Fire Bolt": 5, "Warmth": 1, "Frozen Armor": 1, "Static Field": 1}, SorceressSoloLeveling},
		{"sorceress", 12, map[string]int{"Charged Bolt": 9, "Static Field": 1}, "fallback"},
		{"paladin", 1, nil, PaladinV2},
		{"paladin", 9, map[string]int{"Might": 3, "Holy Fire": 3, "Resist Fire": 2}, "paladin-normal30"},
	} {
		if got := SelectBuild(c.class, c.lvl, c.owned); got != c.want {
			t.Errorf("%s clvl %d %v: %q, want %q", c.class, c.lvl, c.owned, got, c.want)
		}
	}
}
