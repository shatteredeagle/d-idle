package leveler

import "testing"

// hammerorder: the default Paladin table (v2) buys Holy Bolt before clvl 18 and Blessed Hammer from clvl 18, so Hammer is
// known at clvl 20 (it refilled Holy Fire first and reached Hammer about clvl 28). Two builds: the legacy table keeps its
// first Hammer at clvl 21 and the Hammerdin guide table keeps clvl 18. Source: EXP + skills.txt, not verified live.
func TestPaladinV2HammerFromClvl18(t *testing.T) {
	// firstHammer returns the clvl of the first Hammer point, the Holy Bolt points bought before it and the Hammer
	// points held at clvl 20.
	firstHammer := func(name string) (first, bolt, hammer20 int) {
		lb, err := LoadBuild(name, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range lb.Rows {
			for _, s := range r.Skills {
				if s.Skill == "Holy Bolt" && first == 0 {
					bolt += s.Points
				}
				if s.Skill == "Blessed Hammer" {
					if first == 0 {
						first = r.Clvl
					}
					if r.Clvl <= 20 {
						hammer20 += s.Points
					}
				}
			}
		}
		return
	}
	if first, bolt, h20 := firstHammer("paladin-normal30-v2"); first != 18 || bolt != 1 || h20 < 1 {
		t.Errorf("v2: first Hammer clvl %d, Holy Bolt before it %d, Hammer points by clvl 20 %d", first, bolt, h20)
	}
	if first, _, _ := firstHammer("paladin-normal30"); first != 21 {
		t.Errorf("legacy paladin-normal30 first Hammer clvl %d, want 21 (unchanged)", first)
	}
	if first, _, _ := firstHammer("paladin_hammerdin_guide"); first != 18 {
		t.Errorf("hammerdin guide first Hammer clvl %d, want 18", first)
	}
}
