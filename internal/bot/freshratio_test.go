package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// actOneMLvl is normalMLvl plus the monster levels of the Monastery road (V: monstats.txt and Levels.txt, read in
// docs/research/act1-leveling-curve-2026-12-04.md section 2); the shipped fallback table stops at the Mausoleum.
func actOneMLvl(area int) int {
	if ml, ok := map[int]int{27: 8, 29: 10, 35: 11, 36: 12, 37: 12, 34: 10, 33: 10}[area]; ok {
		return ml
	}
	return normalMLvl[area]
}

// The act1curve research (2026-12-04): a clvl 15 to 20 Sorceress cleared Catacombs 2 to 4 (100 to 140 XP per kill) and then
// spent 585 of 1702 game minutes in fields paying 3 to 70 XP per minute, because the XP fallback takes the best open field
// however poor it is. A class whose plan row sets fresh_xp_ratio starts a fresh game (Pick reports nothing) when the best
// open field pays under that share of the best cleared field still in its window.
func TestPickStartsFreshGameInsteadOfPoorFieldsPerClassData(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	cleared := map[int]bool{35: true, 36: true, 37: true, 13: true, 19: true, 6: true}
	for _, level := range []int{15, 16, 17, 19, 20} {
		xp := func(st Step) float64 { return areaXP(level, st.Area, actOneMLvl(st.Area), d2.Normal) }
		o := PickOptions{Acts: map[int]bool{1: true}, Exclude: cleared, Cleared: cleared, Floor: worthFloor, FullKit: true, Margin: 0, Slack: 1, XP: xp, Merc: true}

		o.Class = "sorceress"
		if s, ok := p.Pick("normal", level, o); ok {
			t.Errorf("Sorceress clvl %d: picked %d %s (%.1f XP) with the Catacombs cleared, want a fresh game", level, s.Area, s.Name, xp(s))
		}
		// the same situation for the Paladin (no ratio in its row): the old XP fallback stays, nothing changes for it
		o.Class, o.Melee = "paladin", true
		if _, ok := p.Pick("normal", level, o); !ok {
			t.Errorf("Paladin clvl %d: no pick, the Paladin row has no fresh_xp_ratio and must keep the fallback", level)
		}
	}
	// the Catacombs still open: the plan order stands for the Sorceress
	delete(cleared, 36)
	xp := func(st Step) float64 { return areaXP(16, st.Area, actOneMLvl(st.Area), d2.Normal) }
	o := PickOptions{Acts: map[int]bool{1: true}, Exclude: cleared, Cleared: cleared, Floor: worthFloor, FullKit: true, Slack: 1, XP: xp, Class: "sorceress", Merc: true}
	if s, ok := p.Pick("normal", 16, o); !ok || s.Area != 36 {
		t.Errorf("Catacombs 3 open: got %+v %v", s, ok)
	}
}

// The rule is data: the same Paladin situation refuses once its row carries a ratio, and the rule is gone again with the row.
func TestFreshRatioIsPlanData(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	cleared := map[int]bool{35: true, 36: true, 37: true, 34: true, 33: true}
	xp := func(st Step) float64 { return areaXP(16, st.Area, actOneMLvl(st.Area), d2.Normal) }
	o := PickOptions{Acts: map[int]bool{1: true}, Exclude: cleared, Cleared: cleared, Floor: worthFloor, FullKit: true, Melee: true, Slack: 1, XP: xp, Class: "paladin", Merc: true}
	if _, ok := p.Pick("normal", 16, o); !ok {
		t.Fatal("setup: the Paladin falls back to an open field")
	}
	p.FreshXP = map[string]map[string]FreshRule{"normal": {"paladin": {Ratio: 0.5}}}
	if s, ok := p.Pick("normal", 16, o); ok {
		t.Errorf("ratio 0.5 on the Paladin row: picked %d %s", s.Area, s.Name)
	}
	delete(p.FreshXP["normal"], "paladin")
	if _, ok := p.Pick("normal", 16, o); !ok {
		t.Error("ratio removed: the fallback is back")
	}
}
