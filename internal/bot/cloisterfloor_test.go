package bot

import "testing"

// d2-sme EXP 2026-11-30 (docs/research/sorc-clvl16-plateau.md finding 3, not verified live): a cold Sorceress lost 100 to
// 190 life in the Outer Cloister and Barracks at clvl 15-16, so the caster entry of Outer Cloister (27) and Jail 1 (29)
// is 18. Melee classes keep their old entries through melee_enter_clvl. Two classes: Sorceress and Paladin.
func TestPickCasterCloisterJailEntry18(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	act1 := map[int]bool{1: true}
	ex := map[int]bool{}
	for _, a := range []int{35, 36, 37} {
		ex[a] = true
	}
	for _, melee := range []bool{false, true} {
		for lvl := 15; lvl <= 17; lvl++ {
			s, ok := p.Pick("normal", lvl, PickOptions{Acts: act1, Exclude: ex, Melee: melee, Merc: true})
			if hit := ok && (s.Area == 27 || s.Area == 29); hit != melee {
				t.Errorf("melee=%v clvl %d: pick %+v %v, want a Cloister/Jail step only for the melee class", melee, lvl, s, ok)
			}
		}
		s, ok := p.Pick("normal", 18, PickOptions{Acts: act1, Exclude: ex, Melee: melee, Merc: true})
		if !ok || s.Area != 27 && s.Area != 29 {
			t.Errorf("melee=%v clvl 18: pick %+v %v, want Cloister or Jail", melee, s, ok)
		}
	}
	caster, melee := PickOptions{Merc: true}, PickOptions{Melee: true, Merc: true}
	for _, st := range p.Steps["normal"] {
		if st.Area == 27 || st.Area == 29 {
			if st.entry(caster) != 18 || st.entry(melee) >= 15 {
				t.Errorf("area %d: caster entry %d melee entry %d", st.Area, st.entry(caster), st.entry(melee))
			}
		}
	}
}
