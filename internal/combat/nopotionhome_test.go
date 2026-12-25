package combat

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Card baregold: combat.noPotionHomePct 0 leaves decideBase unchanged; set, a hero with an empty belt, a scroll and no fight
// goes home below the line. The rule reads no class; two life bars (Barbarian-sized and Sorceress-sized) stand in for the builds.
func TestNoPotionHome(t *testing.T) {
	if d := env.DefaultCombatTuning(); d.NoPotionHomePct != 0 {
		t.Fatalf("combat.noPotionHomePct default %d, want 0 (dark)", d.NoPotionHomePct)
	}
	var full Belt
	full.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, b := range []struct {
		name string
		max  int
	}{{"barbarian", 700}, {"sorceress", 300}} {
		mk := func(pct int, mod func(*SafetyInput)) SafetyInput {
			in := SafetyInput{Life: b.max * pct / 100, Max: b.max, HasPortal: true, HealReady: true, Tune: env.DefaultCombatTuning()}
			if mod != nil {
				mod(&in)
			}
			return in
		}
		on := func(in *SafetyInput) { in.Tune.NoPotionHomePct = 70 }
		for _, c := range []struct {
			name string
			in   SafetyInput
			want SafetyAction
		}{
			{"knob 0, belt 0, 63%: unchanged", mk(63, nil), SafetyNone},
			{"knob 1, belt 0, 63%: portal", mk(63, on), TownPortal},
			{"knob 1, 80%: stays", mk(80, on), SafetyNone},
			{"knob 1, no scroll: stays", mk(63, func(in *SafetyInput) { on(in); in.HasPortal = false }), SafetyNone},
			{"knob 1, in a fight: not this rule", mk(63, func(in *SafetyInput) { on(in); in.InFight = true }), SafetyNone},
			{"knob 1, potion in belt: not this rule", mk(63, func(in *SafetyInput) { on(in); in.Belt = full }), SafetyNone},
		} {
			if got := Decide(c.in); got != c.want {
				t.Errorf("%s %s: got %v, want %v", b.name, c.name, got, c.want)
			}
		}
	}
}
