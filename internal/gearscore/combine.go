package gearscore

import (
	"errors"
	"fmt"
	"math"
)

// The combined derived scorer (card gscombine, study docs/probes/gswire-study-2026-12-23.md section 0 gaps a and b).
// One entry point folds the derived skill, rate and mana weights and the survival margin into one item score for one
// hero and build. Every other term is SoloLeveling's (Weights.score), so with no margin the result is exactly the
// SoloLeveling arm plus the three derived replacements; owner decision 2026-12-23: the derived score must match
// SoloLeveling first and may diverge only where earned runs show ours does better. All data comes in through the
// SkillModel, RateModel, ManaModel and MarginProvider interfaces: this hero package imports no internal/power and no
// bot or core package (coordinator decision 2026-12-23, option a). Weights.Score is unchanged.

// ErrNoMargin is returned when the derived scorer needs the survival margin and has no MarginProvider.
var ErrNoMargin = errors.New("gearscore: derived score needs a margin provider and has none")

// MarginUnit is the score one unit of survival margin is worth (U: a placeholder calibration, the margin units are
// those of the provider; a scale of 100 puts one full margin unit next to a few hundred points of defence terms. It
// has no earned evidence yet, so a caller that wants the SoloLeveling-matching arm passes no margin provider).
const MarginUnit = 100.0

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
	Margin MarginProvider // nil: no margin term
	// RequireMargin makes a missing Margin an error (ErrNoMargin) instead of a score without the term.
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
	return &Derived{W: w, Skills: sw, Rates: rw, Mana: mw, Margin: margin, RequireMargin: requireMargin}, nil
}

// Score is the combined derived worth of it worn by h in place of replaced (nil: empty slot). A piece the hero cannot
// wear scores 0 with no margin term. The margin term is MarginUnit times the provider's margin of it over replaced; a
// provider error is returned, never turned into 0.
func (d *Derived) Score(it Item, h Hero, replaced *Item) (Result, error) {
	if d == nil || d.W == nil {
		return Result{}, errors.New("gearscore: derived scorer is not built")
	}
	if d.RequireMargin && d.Margin == nil {
		return Result{}, ErrNoMargin
	}
	r, err := d.W.score(it, h, replaced, &d.Skills, &d.Rates, &d.Mana)
	if err != nil || d.Margin == nil || it.ReqLvl > h.Level || it.ReqStr > h.Str || it.ReqDex > h.Dex {
		return r, err
	}
	m, err := d.Margin.ItemMargin(h, it, replaced)
	if err != nil {
		return Result{}, fmt.Errorf("gearscore: derived margin of %s: %w", it.Slot, err)
	}
	if math.IsNaN(m) || math.IsInf(m, 0) {
		return Result{}, fmt.Errorf("gearscore: derived margin of %s is %v", it.Slot, m)
	}
	r.Score += MarginUnit * m
	r.Notes = append(r.Notes, fmt.Sprintf("margin %.3f x %.0f", m, MarginUnit))
	return r, nil
}
