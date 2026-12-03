package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

var cls = map[string]d2.Class{"paladin": d2.Paladin, "sorceress": d2.Sorceress}

// TestLevelPlanAct2Pick: with Acts [1,2] the Paladin's v3 Act 2 slices (levelplan-normal.json, XP ranked from the
// Act 2 population run) win from the Andariel floor on, and the Act 2 fields rank by their window; with Acts [1] (the
// default) every Act 1 pick is unchanged. The Sorceress has no active plan and uses the progression rows, so she
// is the second build: she must also reach Act 2 only when it is allowed.
func TestLevelPlanAct2Pick(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	act1 := map[int]bool{1: true}
	both := map[int]bool{1: true, 2: true}
	pick := func(class string, level int, acts map[int]bool) Step {
		t.Helper()
		st, ok := p.Pick("normal", level, PickOptions{Class: class, Melee: MeleeTank(cls[class]), FullKit: true, Merc: true, Acts: acts})
		if !ok {
			t.Fatalf("%s clvl %d acts %v: nothing picked", class, level, acts)
		}
		return st
	}
	// Paladin: Act 2 area by level, ranked by the data windows (the Act 2 acts set, as allowedActs gives it once Act 2 is open).
	// 26 stays on Ancient Tunnels: the tombs slice is held back (needs the Summoner, reach is not data yet).
	want := map[int]int{17: 43, 19: 44, 21: 61, 22: 65, 24: 65, 26: 65}
	for lvl, area := range want {
		st := pick("paladin", lvl, both)
		if st.Area != area {
			t.Errorf("Paladin clvl %d Acts [1,2]: area %d %s, want %d", lvl, st.Area, st.Name, area)
		}
		if p.Act(st.Area) != 2 {
			t.Errorf("Paladin clvl %d Acts [1,2]: area %d is not in Act 2", lvl, st.Area)
		}
	}
	if st := pick("paladin", 16, both); st.Area != 42 {
		t.Errorf("Paladin clvl 16 Acts [1,2]: area %d, want Dry Hills (42), the waypoint field", st.Area)
	}
	// Act 1 behaviour unchanged: with Acts [1] (and nil Acts less the Act 2 rows) the pick never leaves Act 1, and
	// the Act 1 pick equals the one the plan made before the Act 2 rows existed (the Act 1 steps in order).
	for lvl := 1; lvl <= 30; lvl++ {
		st := pick("paladin", lvl, act1)
		if p.Act(st.Area) != 1 {
			t.Errorf("Paladin clvl %d Acts [1]: area %d is not in Act 1", lvl, st.Area)
		}
	}
	if st := pick("paladin", 20, act1); st.Area != 33 {
		t.Errorf("Paladin clvl 20 Acts [1]: area %d, want the Cathedral (33), the last of catacombs_late, as before (120 Act 1 picks, both classes, merc and no merc, clvl 1-30, byte-identical with the pre-change data: dump diff)", st.Area)
	}
	// Sorceress: the progression rows; Act 1 only stays in Act 1, and the class never gets the Paladin's steps.
	for lvl := 1; lvl <= 30; lvl++ {
		if st := pick("sorceress", lvl, act1); p.Act(st.Area) != 1 {
			t.Errorf("Sorceress clvl %d Acts [1]: area %d is not in Act 1", lvl, st.Area)
		}
	}
	sor := pick("sorceress", 22, both)
	if p.Act(sor.Area) != 2 {
		t.Errorf("Sorceress clvl 22 Acts [1,2]: area %d %s, want an Act 2 row of progression-normal", sor.Area, sor.Name)
	}
	for _, s := range p.ClassSteps["normal"]["sorceress"] {
		t.Errorf("Sorceress has v3 step %+v; she is review-only", s)
	}
}

// Acts [1,2] with the hero still in Act 1: allowedActs offers Act 2 only once its town waypoint is active, so the
// picker never returns an area the boat has not reached (review fablerev3 finding 1). Both builds.
func TestAllowedActsNeedsOpenAct(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		r := newRig(t, func(c *Config, _ *Deps, _ *env.Tuning) { c.Acts = []int{1, 2} }).r
		s := &d2.Snapshot{Player: &d2.Player{Class: class, Act: 0, Area: 1, Level: 26}}
		if got := r.allowedActs(s); got[2] || !got[1] {
			t.Fatalf("%v in Act 1, Act 2 not opened: %v, want only Act 1", class, got)
		}
		for lvl := 16; lvl <= 30; lvl++ {
			st, ok := r.d.Plan.Pick("normal", lvl, PickOptions{Class: planClass(class), Melee: MeleeTank(class), FullKit: true, Merc: true, Acts: r.allowedActs(s)})
			if ok && r.d.Plan.Act(st.Area) != 1 {
				t.Errorf("%v clvl %d, Act 2 closed: picked area %d of act %d", class, lvl, st.Area, r.d.Plan.Act(st.Area))
			}
		}
		r.markTouched(s, r.d.Plan.Towns[2]) // the Lut Gholein waypoint
		if got := r.allowedActs(s); !got[1] || !got[2] {
			t.Errorf("%v with the Act 2 town waypoint active: %v, want Acts 1 and 2", class, got)
		}
	}
}

// In Act 2 the floors follow the hero's own plan: a Paladin never starts at Sewers Level 2 (48, not in its plan), a
// Sorceress keeps the progression rows (review fablerev3 finding 2).
func TestAct2FloorsFollowClassPlan(t *testing.T) {
	r := newRig(t).r
	for _, c := range []struct {
		class d2.Class
		lvl   int
	}{{d2.Paladin, 17}, {d2.Paladin, 24}, {d2.Sorceress, 17}} {
		s := &d2.Snapshot{Player: &d2.Player{Class: c.class, Act: 1, Area: areaLutGholein, Level: c.lvl}}
		want := r.d.Plan.stepsFor("normal", planClass(c.class))
		var first int
		for _, st := range want {
			if !r.d.Plan.IsTown(st.Area) && r.d.Plan.Act(st.Area) == 2 {
				first = st.Area
				break
			}
		}
		if first == 0 {
			t.Fatalf("%v: no Act 2 step", c.class)
		}
		if got := r.firstFieldArea(s); got != first {
			t.Errorf("%v clvl %d firstFieldArea %d, want %d", c.class, c.lvl, got, first)
		}
		if a, ok := r.starveStep(s, "normal"); !ok || a != first {
			t.Errorf("%v clvl %d starveStep %d %v, want %d", c.class, c.lvl, a, ok, first)
		}
		if c.class == d2.Paladin && first == 48 {
			t.Errorf("Paladin Act 2 floor is Sewers Level 2")
		}
	}
}
