package gearscore

import "errors"

// The combined derived scorer (card gscombine, study docs/probes/gswire-study-2026-12-23.md section 0 gaps a and b).
// One entry point folds the derived skill, rate, mana and defence (survival margin) weights into one item score for one
// hero and build. Every other term is SoloLeveling's (Weights.score), so with no margin the result is exactly the
// SoloLeveling arm plus the three derived replacements; owner decision 2026-12-23: the derived score must match
// SoloLeveling first and may diverge only where earned runs show ours does better. All data comes in through the
// SkillModel, RateModel, ManaModel and MarginProvider interfaces: this hero package imports no internal/power and no
// bot or core package (coordinator decision 2026-12-23, option a). Weights.Score is unchanged.

// DerivedModels are the three data sources of the derivation.
type DerivedModels struct {
	Skills SkillModel
	Rates  RateModel
	Mana   ManaModel
}

// DerivedPlan is the build's skill, attack-rate and mana situation. Rate.Attack and Mana.Attack default to the attack
// the skill derivation chose, Mana.AttackLevel to its points (at most 20 is the caller's decision), Mana.Rates is
// filled from the derived rate weights.
type DerivedPlan struct {
	Skill SkillPlan
	Rate  RatePlan
	Mana  ManaPlan
}

// Derived is the derived scorer of one hero and build. Build it with Weights.NewDerived.
type Derived struct {
	W      *Weights
	Skills SkillWeights
	Rates  RateWeights
	Mana   ManaWeights
	// Defense is the margin-derived defence path (derive_defense.go); nil keeps SoloLeveling's life, defence, block,
	// belt and resist terms.
	Defense *DefenseWeights
	// RequireMargin makes a missing Defense an error (ErrNoMargin, derive_defense.go) instead of a score on
	// SoloLeveling's defensive terms.
	RequireMargin bool
}

// NewDerived derives the skill, rate and mana weights of plan (class, build and attack errors name what is unknown;
// see the three Derived*Weights) and returns the combined scorer. margin may be nil unless requireMargin.
func (w *Weights) NewDerived(m DerivedModels, plan DerivedPlan, margin MarginProvider, requireMargin bool) (*Derived, error) {
	if requireMargin && margin == nil {
		return nil, ErrNoMargin
	}
	if m.Skills == nil || m.Rates == nil || m.Mana == nil {
		return nil, errors.New("gearscore: derived score needs a skill, a rate and a mana model")
	}
	sw, err := w.DerivedSkillWeights(m.Skills, plan.Skill)
	if err != nil {
		return nil, err
	}
	rp := plan.Rate
	if rp.Attack == "" {
		rp.Attack = sw.Attack
	}
	rw, err := w.DerivedRateWeights(m.Rates, rp)
	if err != nil {
		return nil, err
	}
	mp := plan.Mana
	if mp.Attack == "" {
		mp.Attack = rw.Attack
	}
	if mp.AttackLevel == 0 && mp.Attack == sw.Attack {
		mp.AttackLevel = sw.AttackLevel
	}
	mp.Rates = rw
	mw, err := w.DerivedManaWeights(m.Mana, mp)
	if err != nil {
		return nil, err
	}
	d := &Derived{W: w, Skills: sw, Rates: rw, Mana: mw, RequireMargin: requireMargin}
	if margin != nil {
		df, err := w.DerivedDefenseWeights(margin, plan.Skill.Class, plan.Skill.Build, DefenseUnit)
		if err != nil {
			return nil, err
		}
		d.Defense = &df
	}
	return d, nil
}

// Score is the combined derived worth of it worn by h in place of replaced (nil: empty slot). A piece the hero cannot
// wear scores 0. With Defense set the life, defence, block, belt and resist terms are the margin worth of derive_defense.go
// (a provider error is returned, never turned into 0); without it they are SoloLeveling's.
func (d *Derived) Score(it Item, h Hero, replaced *Item) (Result, error) {
	if d == nil || d.W == nil {
		return Result{}, errors.New("gearscore: derived scorer is not built")
	}
	if d.RequireMargin && d.Defense == nil {
		return Result{}, ErrNoMargin
	}
	return d.W.score(it, h, replaced, &d.Skills, &d.Rates, &d.Mana, d.Defense)
}
