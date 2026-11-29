package bot

import "testing"

// XP window rule (docs/leveler.md, worthFloor): a field whose leave level is more than Floor (4) levels below the hero
// is worthless; Pick refuses it when a better area is excluded and cleared (an area only avoided for a while keeps the old fallback, TestPickFloorIgnoresAvoidedAreas; the caller then starts a fresh game).
// The Paladin plan data covers clvl 15 to 24 with the Catacombs and the Tower Cellars, so a clvl 18 to 22 hero is never
// sent to a field of clvl 1 to 13 (V lab 2026-11-29, paladinlate: the played-clone Paladin plateaued there).
func TestNoStaleFieldForAHighLevelHero(t *testing.T) {
	p, _ := LoadPlan("")
	guard := map[int]bool{}
	for a := 28; a <= 37; a++ {
		guard[a] = true
	}
	both := map[int]bool{}
	for a := range guard {
		both[a] = true
	}
	for a := 21; a <= 24; a++ {
		both[a] = true
	}
	for _, class := range []string{"paladin", "sorceress"} {
		for _, lv := range []int{18, 20, 22} {
			// nothing excluded: a Catacombs level for both classes
			s, ok := p.Pick("normal", lv, PickOptions{Acts: map[int]bool{1: true}, Class: class, FullKit: true, Floor: worthFloor, Merc: true})
			if !ok || s.Area != 35 && s.Area != 36 && s.Area != 37 {
				t.Errorf("%s clvl %d: nothing excluded picked %d %s ok=%v, want a Catacombs level", class, lv, s.Area, s.Name, ok)
			}
			// the Barracks road guarded and the cellars cleared: no stale field (a fresh game starts instead), with and without the XP rank
			for _, withXP := range []bool{false, true} {
				o := PickOptions{Acts: map[int]bool{1: true}, Exclude: both, Cleared: both, Class: class, FullKit: true, Floor: worthFloor, Merc: true}
				if withXP {
					o.XP = func(st Step) float64 { return areaXP(lv, st.Area, normalMLvl[st.Area], 0) }
				}
				// only the Paladin has an active v3 plan; the Sorceress keeps the progression rows (reported, not asserted)
				if s, ok := p.Pick("normal", lv, o); ok && lv-s.LeaveLvl > worthFloor && class == "paladin" {
					t.Errorf("%s clvl %d xp=%v: picked %d %s (window ends %d), more than %d levels below the hero", class, lv, withXP, s.Area, s.Name, s.LeaveLvl, worthFloor)
				}
			}
		}
	}
	// the Barracks road guarded only: the Paladin falls back to the Tower Cellars, never a clvl 1 to 13 field
	for _, lv := range []int{18, 20, 22} {
		s, ok := p.Pick("normal", lv, PickOptions{Acts: map[int]bool{1: true}, Exclude: guard, Class: "paladin", FullKit: true, Floor: worthFloor, Merc: true})
		if !ok || s.Area < 21 || s.Area > 24 {
			t.Errorf("paladin clvl %d guarded: picked %d %s ok=%v, want a Tower Cellar", lv, s.Area, s.Name, ok)
		}
	}
}
