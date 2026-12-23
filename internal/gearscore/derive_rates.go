package gearscore

import "fmt"

// Derived FCR and IAS weights (card gsderiverate, study docs/research/gearscore-derivation-2026-12-23.md section 3,
// row "FCR, IAS"). SoloLeveling weighs faster cast rate and attack speed with flat per-percent constants chosen by the
// build's caster flag (FCR 5 or 0.5, IAS 0 or 4, Assassin 2 and 4). Here the worth of an item's FCR or IAS is the
// speed-up of the build's main attack: the ticks of one use (the game's own frame tables, V run in skilldamage.json)
// before and after the item. Ticks fall in steps, so a point between two breakpoints is worth nothing and the point
// that reaches one is worth the whole step. Only the stat that shortens the main attack counts (FCR for a spell, IAS
// for a weapon skill); the other is worth zero for that build. Like the skill terms this is a SEPARATE path:
// Weights.Score is unchanged, nothing in the bot calls it yet, and the frame data is injected (RateModel) because
// this hero package must not import internal/power (coordinator decision 2026-12-23, option a).

// Kinds of rate a RateModel reports.
const (
	RateCast   = "cast"   // shortened by faster cast rate
	RateAttack = "attack" // shortened by increased attack speed
)

// RateQuery asks for the length of one use of a skill under a total gear rate.
type RateQuery struct {
	Class       string // class code or name of the build
	Skill       string
	WeaponClass string // animation weapon class of the wielded weapon ("1HS", "BOW", ...); "" lets the model default it
	WSM         int    // weapon speed modifier of the wielded weapon (attack skills only)
	FCR, IAS    int    // totals worn, never negative
}

// RateModel is the frame data the derivation reads.
type RateModel interface {
	// Ticks is the game ticks of one use (including the skill's own minimum delay) and which stat shortens it. An
	// unknown class, skill, weapon class or speed modifier is an error naming it.
	Ticks(q RateQuery) (ticks int, kind string, err error)
}

// RatePlan is the build's attack: the skill that is used most and what it is swung with, and the rate already worn
// from the other slots (the piece scored is not part of it).
type RatePlan struct {
	Class       string
	Build       string
	Attack      string // main attack; required
	WeaponClass string
	WSM         int
	HaveFCR     int
	HaveIAS     int
}

// rateCap is the largest total tabulated; the game's own tables end at 200 (cast) and the model clamps beyond.
const rateCap = 400

// RateWeights is the derived worth of FCR and IAS of one build.
type RateWeights struct {
	Attack      string
	Kind        string // RateCast or RateAttack: the stat that counts
	BaseTicks   int    // ticks of one use at the worn rate
	HaveFCR     int
	HaveIAS     int
	TicksAtRate []int // ticks of one use at total rate 0..rateCap of the counting stat
}

// RateUnit is the score a +100 percent attack-rate gain (half the ticks) is worth: the one anchor of the derivation.
// Set so that the median value of +20 faster cast rate from nothing over the cast-kind shipped sololeveling_* builds
// of the two test classes (Sorceress, Paladin) is SoloLeveling's 5 per point times 20 = 100 (U: a calibration to the
// reference, not a derived number; TestRateUnitAnchor recomputes it).
const RateUnit = 550.0

// DerivedRateWeights derives the rate weights of plan's build. Unknown class, a build that is not of that class, a
// missing attack, or a skill, class or weapon class the model cannot place is an error naming it.
func (w *Weights) DerivedRateWeights(m RateModel, plan RatePlan) (RateWeights, error) {
	class := ClassOf(Hero{Class: plan.Class})
	if _, ok := w.Classes[class]; !ok {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: unknown class %q", plan.Class)
	}
	bl, ok := w.Builds[plan.Build]
	if !ok {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: unknown build %q", plan.Build)
	}
	if bl.Class != class {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q is a %s build, plan class is %q", plan.Build, bl.Class, plan.Class)
	}
	if plan.Attack == "" {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q has no main attack", plan.Build)
	}
	if plan.HaveFCR < 0 || plan.HaveIAS < 0 {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q: negative worn rate", plan.Build)
	}
	q := RateQuery{Class: plan.Class, Skill: plan.Attack, WeaponClass: plan.WeaponClass, WSM: plan.WSM}
	_, kind, err := m.Ticks(q)
	if err != nil {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q: %w", plan.Build, err)
	}
	if kind != RateCast && kind != RateAttack {
		return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q: skill %q has rate kind %q", plan.Build, plan.Attack, kind)
	}
	rw := RateWeights{Attack: plan.Attack, Kind: kind, HaveFCR: plan.HaveFCR, HaveIAS: plan.HaveIAS,
		TicksAtRate: make([]int, rateCap+1)}
	for v := 0; v <= rateCap; v++ {
		q.FCR, q.IAS = 0, 0
		if kind == RateCast {
			q.FCR = v
		} else {
			q.IAS = v
		}
		t, k, err := m.Ticks(q)
		if err != nil {
			return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q: %w", plan.Build, err)
		}
		if t < 1 || k != kind {
			return RateWeights{}, fmt.Errorf("gearscore: derived rates: build %q: skill %q gives %d ticks (kind %q)", plan.Build, plan.Attack, t, k)
		}
		rw.TicksAtRate[v] = t
	}
	rw.BaseTicks = rw.TicksAtRate[rw.have()]
	return rw, nil
}

func (rw RateWeights) have() int {
	if rw.Kind == RateCast {
		return min(rw.HaveFCR, rateCap)
	}
	return min(rw.HaveIAS, rateCap)
}

// Value is the score of an item's FCR and IAS: RateUnit times the relative attack-rate gain (ticks before over ticks
// after, minus one) of the counting stat; the other stat is worth zero. A negative item value loses the same way.
func (rw RateWeights) Value(fcr, ias int) float64 {
	add := ias
	if rw.Kind == RateCast {
		add = fcr
	}
	h := rw.have()
	after := min(max(h+add, 0), rateCap)
	return RateUnit * (float64(rw.TicksAtRate[h])/float64(rw.TicksAtRate[after]) - 1)
}

// ScoreWithRates is Score with the FCR and IAS terms replaced by the derived rate worth; every other term is
// SoloLeveling's. Comparing two pieces for one slot is meaningful as for Score; the worn rate of the other slots is
// rw.HaveFCR and rw.HaveIAS.
func (w *Weights) ScoreWithRates(it Item, h Hero, replaced *Item, rw RateWeights) (Result, error) {
	return w.score(it, h, replaced, nil, &rw, nil, nil)
}

// ScoreDerived replaces both the skill weights and the rate terms; either may be nil to keep SoloLeveling's.
func (w *Weights) ScoreDerived(it Item, h Hero, replaced *Item, sw *SkillWeights, rw *RateWeights) (Result, error) {
	return w.score(it, h, replaced, sw, rw, nil, nil)
}
