package leveler

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town/sim"
)

func weaponCand(score float64, ranged bool) Cand {
	c := Cand{Score: score, Slots: []int{d2.BodyRHand}, Usable: true, Ranged: ranged}
	if ranged {
		c.Lift = wLauncher
		c.Score += wLauncher
	}
	return c
}

// The 1000 launcher lift sat inside the 1.10 margin and froze a worn Short Bow (2.5) against a Hunter's Bow (5.0);
// two launchers are now compared without it, and a melee weapon never takes a bow's slot.
func TestChooseGearUpgradesWornLauncher(t *testing.T) {
	worn := map[int]Cand{d2.BodyRHand: weaponCand(2.5, true)}
	if sw := chooseGear(worn, []Cand{weaponCand(5, true)}); len(sw) != 1 || sw[0].Slot != d2.BodyRHand || sw[0].Gain != 2.5 {
		t.Errorf("better bow: swaps %+v, want one main-hand swap with gain 2.5", sw)
	}
	if sw := chooseGear(worn, []Cand{weaponCand(2.7, true)}); len(sw) != 0 {
		t.Errorf("marginally better bow: swaps %+v, want none (margin kept)", sw)
	}
	if sw := chooseGear(worn, []Cand{weaponCand(6.8, false)}); len(sw) != 0 {
		t.Errorf("scepter over a worn bow: swaps %+v, want none", sw)
	}
	// melee build, nothing ranged: the rule is the old one
	melee := map[int]Cand{d2.BodyRHand: weaponCand(10, false)}
	if sw := chooseGear(melee, []Cand{weaponCand(10.5, false)}); len(sw) != 0 {
		t.Errorf("melee within margin: swaps %+v", sw)
	}
	if sw := chooseGear(melee, []Cand{weaponCand(15, false)}); len(sw) != 1 {
		t.Errorf("melee clear upgrade: swaps %+v", sw)
	}
}

// rescoreGear's gear score replaces the lift; it is added back for a launcher (an Amazon that shoots) and only then.
func TestRescoreGearKeepsLauncherLift(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	for _, tc := range []struct {
		cls   d2.Class
		build string
		lift  float64
	}{
		{d2.Amazon, "sololeveling_amazon_start", wLauncher},
		{d2.Barbarian, "sololeveling_barbarian_start", 0},
	} {
		l := New(r.Env, Options{Build: tc.build})
		bare, lifted := ringOf(t, r, d2.Stats{}), ringOf(t, r, d2.Stats{})
		lifted.Lift = tc.lift
		if a, b := scoreRing(t, l, tc.cls, bare), scoreRing(t, l, tc.cls, lifted); b-a != tc.lift {
			t.Errorf("%s: lifted %v bare %v, want a difference of %v", tc.cls, b, a, tc.lift)
		}
	}
}
