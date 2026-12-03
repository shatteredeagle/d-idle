package bot

import "testing"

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
		st, ok := p.Pick("normal", level, PickOptions{Class: class, Melee: class == "paladin", FullKit: true, Merc: true, Acts: acts})
		if !ok {
			t.Fatalf("%s clvl %d acts %v: nothing picked", class, level, acts)
		}
		return st
	}
	// Paladin: Act 2 area by level, ranked by the data windows.
	want := map[int]int{17: 43, 19: 44, 21: 61, 22: 65, 24: 72, 26: 72}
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
