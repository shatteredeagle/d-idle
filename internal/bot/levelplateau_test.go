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
			// PALROUTE: the Paladin's catacombs_late slice also farms Catacombs 1 (34) and the Cathedral (33)
			if !ok || s.Area != 35 && s.Area != 36 && s.Area != 37 && !(class == "paladin" && (s.Area == 33 || s.Area == 34)) {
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

// plateau2 (V lab 2026-11-29, paladinrerun: the fields of the window were cleared once and the hero fell to clvl 1 to 13
// fields at 15 to 30 XP/min). With every field whose window still holds the level cleared in this game, Pick reports
// nothing (the caller walks home and starts a fresh game, which respawns them) and never a field below the floor. The
// Paladin plan covers clvl 15 to 24; the other classes' rows end at 18, a cleared Catacombs 4 still counts to clvl 22.
func TestClearedWindowFieldsMeanAFreshGameNotAStaleField(t *testing.T) {
	p, _ := LoadPlan("")
	sets := map[string][]int{
		"paladin":   {33, 34, 35, 36, 21, 22, 23, 24},
		"sorceress": {35, 36, 37},
	}
	for class, cleared := range sets {
		for _, lv := range []int{18, 20, 22} {
			ex := map[int]bool{}
			for _, a := range cleared {
				ex[a] = true
			}
			for _, withXP := range []bool{false, true} {
				o := PickOptions{Acts: map[int]bool{1: true}, Exclude: ex, Cleared: ex, Class: class, FullKit: true, Floor: worthFloor, Merc: true}
				if withXP {
					o.XP = func(st Step) float64 { return areaXP(lv, st.Area, normalMLvl[st.Area], 0) }
				}
				s, ok := p.Pick("normal", lv, o)
				if ok && lv-s.LeaveLvl > worthFloor {
					t.Errorf("%s clvl %d xp=%v: picked %d %s (window ends %d), more than %d levels below the hero", class, lv, withXP, s.Area, s.Name, s.LeaveLvl, worthFloor)
				}
				if ok && (lv >= 23 || class == "paladin" && lv >= 20) { // Sorceress clvl 22: Jail 1 (window ends 18 since sorcfloor) is exactly at the floor
					t.Errorf("%s clvl %d xp=%v: every window field is cleared, picked %d %s instead of a fresh game", class, lv, withXP, s.Area, s.Name)
				}
				// the fresh game refills the best field: nothing cleared, the Catacombs come back
				if s, ok := p.Pick("normal", lv, PickOptions{Acts: map[int]bool{1: true}, Class: class, FullKit: true, Floor: worthFloor, Merc: true}); !ok || s.Area < 35 && !(class == "paladin" && s.Area >= 33) || s.Area > 37 {
					t.Errorf("%s clvl %d after the fresh game: picked %d %s ok=%v, want a Catacombs level", class, lv, s.Area, s.Name, ok)
				}
			}
		}
	}
}
