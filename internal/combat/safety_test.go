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
			in := SafetyInput{Life: b.max * pctLife / 100, Max: b.max, InFight: true, HasPortal: true, Adjacent: 8,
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
