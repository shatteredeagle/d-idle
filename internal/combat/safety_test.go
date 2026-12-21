package combat

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Card portalearly: in a fight a scroll beats the potion below combat.portalEarlyPct. The rule reads no class; two life
// bars (Sorceress-sized and Paladin-sized) stand in for the two builds.
func TestPortalEarly(t *testing.T) {
	var hp Belt
	hp.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, b := range []struct {
		name string
		max  int
	}{{"sorceress", 300}, {"paladin", 900}} {
		for _, soft := range []bool{false, true} {
			mk := func(pctLife int, portal bool, mod func(*SafetyInput)) SafetyInput {
				in := SafetyInput{Life: b.max * pctLife / 100, Max: b.max, Belt: hp, InFight: true, HasPortal: portal, HealReady: true,
					Softcore: soft, Tune: env.DefaultCombatTuning()}
				if mod != nil {
					mod(&in)
				}
				return in
			}
			off := func(in *SafetyInput) { in.Tune.PortalEarlyPct = 0 }
			staged := func(in *SafetyInput) { in.Staged = true }
			blocked := func(in *SafetyInput) { in.Adjacent = 8 }
			for _, c := range []struct {
				name string
				in   SafetyInput
				want SafetyAction
			}{
				{"39 with scroll and potion: portal", mk(39, true, nil), TownPortal},
				{"41 with scroll: drink", mk(41, true, nil), DrinkLife},
				{"39 no scroll: drink", mk(39, false, nil), DrinkLife},
				{"39 exposed cast: guard downgrades to drink", mk(39, true, blocked), DrinkLife},
				{"39 staged: unchanged drink", mk(39, true, staged), DrinkLife},
				{"39 knob 0: old drink", mk(39, true, off), DrinkLife},
			} {
				if got := Decide(c.in); got != c.want {
					t.Errorf("%s soft=%v %s: got %v want %v", b.name, soft, c.name, got, c.want)
				}
			}
		}
	}
	if d := env.DefaultCombatTuning(); d.PortalEarlyPct != 40 {
		t.Errorf("default %d want 40", d.PortalEarlyPct)
	}
}

// Card nopotion: softcore, an exposed cast and nothing to drink used to return nothing between the drink line and the
// chicken line (636 logged cases). It is now a retreat-then-portal (CrowdAbandon). The rule reads no class; two life
// bars (Sorceress-sized and Paladin-sized) stand in for the two builds.
func TestPotionlessRetreatThenPortal(t *testing.T) {
	var hp Belt
	hp.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, b := range []struct {
		name string
		max  int
	}{{"sorceress", 300}, {"paladin", 900}} {
		mk := func(pctLife int, soft bool, mod func(*SafetyInput)) SafetyInput {
			in := SafetyInput{Life: b.max * pctLife / 100, Max: b.max, InFight: true, HasPortal: true, Adjacent: 8, CanRetreat: true,
				Softcore: soft, Tune: env.DefaultCombatTuning()}
			if mod != nil {
				mod(&in)
			}
			return in
		}
		potion := func(in *SafetyInput) { in.Belt, in.HealReady = hp, true }
		cooldown := func(in *SafetyInput) { in.Belt = hp }
		staged := func(in *SafetyInput) { in.Staged = true }
		open := func(in *SafetyInput) { in.Adjacent = 0 }
		for _, c := range []struct {
			name string
			in   SafetyInput
			want SafetyAction
		}{
			{"39 softcore, no potion, exposed: retreat then portal", mk(39, true, nil), CrowdAbandon},
			{"30 softcore, no potion, exposed: retreat then portal", mk(30, true, nil), CrowdAbandon},
			{"26 softcore, no potion, exposed: retreat then portal", mk(26, true, nil), CrowdAbandon},
			{"20 softcore, at the chicken line: portal unchanged", mk(20, true, nil), TownPortal},
			{"39 softcore, no potion, exposed, no step: fight on (card leavefall)", mk(39, true, func(in *SafetyInput) { in.CanRetreat = false }), SafetyNone},
			{"39 softcore, potion ready: drink", mk(39, true, potion), DrinkLife},
			{"39 softcore, potion on cooldown: unchanged none", mk(39, true, cooldown), SafetyNone},
			{"39 softcore, staged: unchanged none", mk(39, true, staged), SafetyNone},
			{"39 softcore, cast not exposed: portal", mk(39, true, open), TownPortal},
			{"39 hardcore, exposed: leave as before", mk(39, false, nil), Chicken},
		} {
			if got := Decide(c.in); got != c.want {
				t.Errorf("%s %s: got %v want %v", b.name, c.name, got, c.want)
			}
		}
	}
}

// Card leavefall (RN6181: 13 hostiles, life low, empty belt, 151 drink-against-leave disagreements per arm): a leave verdict
// that cannot be carried out (a scroll but a refused cast and no step away, or no scroll and no step) falls to the next rung
// in the same look. The rule reads no class; two life bars stand in for the Sorceress and the Paladin. Decide takes no class
// or build, so there is no unknown-class path to test here.
func TestLeaveFall(t *testing.T) {
	var hp Belt
	hp.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, b := range []struct {
		name string
		max  int
	}{{"sorceress", 300}, {"paladin", 900}} {
		for _, soft := range []bool{false, true} {
			mk := func(pctLife int, mod func(*SafetyInput)) SafetyInput {
				in := SafetyInput{Life: b.max * pctLife / 100, Max: b.max, InFight: true, Crowd: 13, Adjacent: 8, HasPortal: true,
					Softcore: soft, Tune: env.DefaultCombatTuning()}
				if mod != nil {
					mod(&in)
				}
				return in
			}
			noScroll := func(in *SafetyInput) { in.HasPortal = false }
			step := func(in *SafetyInput) { in.CanRetreat = true }
			potion := func(in *SafetyInput) { in.Belt, in.HealReady = hp, true }
			open := func(in *SafetyInput) { in.Adjacent = 0 }
			walk := func(in *SafetyInput) { in.Crowd, in.Walking = 15, true }
			arrival := func(in *SafetyInput) { in.Arrival, in.Crowd = true, 3 }
			for _, c := range []struct {
				name string
				in   SafetyInput
				want SafetyAction
			}{
				// the RN6181 state: nothing to drink, a refused cast or no scroll, no step away: fight on
				{"66 scroll, cast refused, no step, no potion: fight on", mk(66, nil), SafetyNone},
				{"66 no scroll, no step, no potion: fight on", mk(66, noScroll), SafetyNone},
				// next rung: a drink when the belt has a potion (crowd drink line 65)
				{"60 scroll, cast refused, no step, potion: drink", mk(60, potion), DrinkLife},
				// next rung: a step away when one exists
				{"66 scroll, cast refused, step exists: retreat", mk(66, step), CrowdRetreat},
				{"66 walking crowd 15, cast refused, no step: no leave verdict", mk(66, walk), SafetyNone},
				{"66 walking crowd 15, cast refused, step: abandon (step, then cast)", mk(66, func(in *SafetyInput) { walk(in); step(in) }), CrowdAbandon},
				{"60 walking crowd 15, cast refused, no step, potion: drink", mk(60, func(in *SafetyInput) { walk(in); potion(in) }), DrinkLife},
				{"66 no scroll, step exists: retreat", mk(66, func(in *SafetyInput) { noScroll(in); step(in) }), CrowdRetreat},
				// unchanged: a cast that will be accepted still leaves
				{"66 scroll, cast open: portal", mk(66, open), TownPortal},
				{"66 walking crowd 15, cast open: abandon", mk(66, func(in *SafetyInput) { walk(in); open(in) }), CrowdAbandon},
				{"66 walking crowd 15, cast open, step exists: abandon", mk(66, func(in *SafetyInput) { walk(in); open(in); step(in) }), CrowdAbandon},
				// arrival: same ladder
				{"arrival, scroll, cast open: abandon", mk(66, func(in *SafetyInput) { arrival(in); open(in) }), CrowdAbandon},
				{"arrival, scroll, cast refused, step: abandon", mk(66, func(in *SafetyInput) { arrival(in); step(in) }), CrowdAbandon},
				{"arrival, scroll, cast refused, no step: no leave verdict", mk(66, arrival), SafetyNone},
				{"arrival, no scroll, step: retreat", mk(66, func(in *SafetyInput) { arrival(in); noScroll(in); step(in) }), CrowdRetreat},
				// the chicken line still leaves a hardcore hero
				{"20 no scroll, no potion: chicken line", mk(20, noScroll), map[bool]SafetyAction{false: Chicken, true: Chicken}[soft]},
			} {
				if got := Decide(c.in); got != c.want {
					t.Errorf("%s soft=%v %s: got %v want %v", b.name, soft, c.name, got, c.want)
				}
			}
		}
	}
}

// The same state asked again after the step failed: the verdict is not repeated more than twice in five looks.
func TestLeaveFallNoRepeat(t *testing.T) {
	in := SafetyInput{Life: 198, Max: 300, InFight: true, Crowd: 13, Adjacent: 8, HasPortal: true, CanRetreat: true,
		Softcore: true, Tune: env.DefaultCombatTuning()}
	same, last := 0, SafetyNone
	for look := 0; look < 5; look++ {
		a := Decide(in)
		if a == last && a != SafetyNone {
			same++
		}
		last = a
		if a == CrowdAbandon || a == CrowdRetreat {
			in.CanRetreat = false // the step went nowhere (retreatFailedRecently)
		}
	}
	if same > 1 {
		t.Errorf("verdict repeated %d times in 5 looks", same+1)
	}
	if a := Decide(in); a != SafetyNone {
		t.Errorf("after a failed step: got %v want none", a)
	}
}
