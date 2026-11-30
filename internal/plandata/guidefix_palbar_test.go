package plandata_test

import (
	"testing"

	"d2lod-bot/internal/leveler"
)

// skillsAt returns the cumulative points per skill after the rows up to and including clvl.
func skillsAt(t *testing.T, name string, clvl int) map[string]int {
	t.Helper()
	b, err := leveler.LoadBuild(name, "")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]int{}
	for _, r := range b.Rows {
		if r.Clvl > clvl {
			break
		}
		for _, s := range r.Skills {
			have[s.Skill] += s.Points
		}
	}
	return have
}

// guidefix-pal-bar (user decision 2026-11-30): Concentration comes right after the first Hammers (Maxroll and Icy Veins
// cast Hammers only with it up); the Hammer total at clvl 30 is 11 level points plus the 2 Izual points. S, not verified live.
func TestPaladinV2ConcentrationWithHammer(t *testing.T) {
	for clvl, want := range map[int]map[string]int{
		18: {"Blessed Hammer": 1, "Blessed Aim": 0, "Concentration": 0},
		19: {"Blessed Hammer": 1, "Blessed Aim": 1, "Concentration": 0},
		20: {"Blessed Hammer": 1, "Blessed Aim": 1, "Concentration": 1},
		30: {"Blessed Hammer": 13, "Blessed Aim": 1, "Concentration": 1},
	} {
		got := skillsAt(t, leveler.PaladinV2, clvl)
		for sk, n := range want {
			if got[sk] != n {
				t.Errorf("paladin v2 at clvl %d: %s %d, want %d", clvl, sk, got[sk], n)
			}
		}
	}
	// the v1 Zeal table is untouched
	if got := skillsAt(t, "paladin-normal30", 22); got["Concentration"] != 0 || got["Blessed Aim"] != 1 {
		t.Errorf("paladin-normal30 at clvl 22: %v", got)
	}
}

// guidefix-pal-bar: with no respec the Barbarian table follows the Singer route before the clvl 30 War Cry respec: no
// filler, no Frenzy, no Battle Orders; Double Swing from 6; the same point count as before (22 level + 3 quest rows).
func TestBarbarianMeleeSingerRoute(t *testing.T) {
	const table = "barbarian_melee_normal30"
	at30 := skillsAt(t, table, 30)
	for _, sk := range []string{"Howl", "Shout", "Double Throw", "Increased Stamina", "Iron Skin", "Frenzy", "Battle Orders"} {
		if at30[sk] != 0 {
			t.Errorf("%s: %d points, neither guide buys it before the clvl 30 respec", sk, at30[sk])
		}
	}
	if g := skillsAt(t, table, 5); g["Bash"] != 1 || g["Axe Mastery"] != 4 || g["Double Swing"] != 0 {
		t.Errorf("clvl 5: %v, want Bash 1, mastery 4 (Den included)", g)
	}
	if g := skillsAt(t, table, 11); g["Double Swing"] != 6 {
		t.Errorf("clvl 11: Double Swing %d, want 6", g["Double Swing"])
	}
	total := 0
	for _, n := range at30 {
		total += n
	}
	if total != 33 {
		t.Errorf("clvl 30 holds %d skill points, want 33 (29 level rows + Den, Radament, Izual x2)", total)
	}
	if at30["Double Swing"] > 20 || at30["Bash"] > 20 {
		t.Errorf("a skill over 20 base points: %v", at30)
	}
}

// Untouched: the Frenzy guide table still buys Frenzy and Battle Orders.
func TestBarbarianFrenzyGuideUntouched(t *testing.T) {
	if g := skillsAt(t, "barbarian_frenzy_guide", 30); g["Frenzy"] < 5 || g["Battle Orders"] != 1 {
		t.Errorf("frenzy guide at 30: %v", g)
	}
}
