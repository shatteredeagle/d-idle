package gearscore

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Derived +skills weights (card gsderiveskill, study docs/research/gearscore-derivation-2026-12-23.md section 3, row 1).
// SoloLeveling weighs +all, +class, +tab and +key skills with hand constants (200, 175, 125, 75). Here the weight comes
// from the build: how much one more level of the item's skills raises the offence of the build's main attack, with each
// synergy of that attack raised by the same item. This is a SEPARATE path: Weights.Score is unchanged, the derived
// weights are computed and reported next to the SoloLeveling ones (ScoreWithSkills swaps only the four skill weights),
// and nothing in the bot calls it yet (wiring into equip decisions is a later card). The skill data is injected
// (SkillModel) because internal/power, internal/data and internal/plandata are bot or core lane, which this hero
// package must not import (coordinator decision 2026-12-23, option a).

// ErrNoDamage is returned by SkillModel.Offence for a skill that deals no damage in the data (auras, buffs, masteries,
// movement). The derived weights count it as zero offence gain; any other error aborts.
var ErrNoDamage = errors.New("gearscore: skill deals no damage in the data")

// SkillModel is the skill data the derivation reads. The class is the three-letter code of the build's class.
type SkillModel interface {
	// Offence is the damage of one use of the skill at the given level (points plus item levels) with every named
	// synergy at synergyPoints (uniform, as internal/power's estimate takes it), in any unit that is the same for every
	// call. An unknown class or skill is an error naming it; a skill without damage returns ErrNoDamage.
	Offence(class, skill string, level int, synergyPoints float64) (float64, error)
	// Synergies are the skills that add damage to the skill; none is not an error.
	Synergies(class, skill string) ([]string, error)
	// Tab is the skill tree page (1 to 3) holding the skill; unknown is an error naming it.
	Tab(class, skill string) (int, error)
}

// SkillPlan is the build's skill allocation: points per skill at the end of the table.
type SkillPlan struct {
	Class  string // class code or name; must be the class of Build
	Build  string // a build id of the weights
	Attack string // main attack; "" lets the derivation pick the damage skill with the most points
	Points map[string]int
}

// SkillWeights are the four skill weights of one build, in the units of weights.json, and how they came about.
type SkillWeights struct {
	All, Class, Tab, Key float64

	Attack        string
	AttackLevel   int
	SynergyPoints float64 // mean points over the attack's named synergies
	TabPage       int     // tab with most of the points
	// Relative offence gain of one more level: all skills, the tab, and one key skill (mean over the build's skills).
	GainAll, GainTab, GainKey float64
}

// SkillUnit is the score a +100 percent offence gain is worth: the one anchor of the derivation. The derived weights
// are relative gains times this unit, so only it ties the skill terms to the other terms of weights.json. It is set so
// that the median +all-skills weight over the shipped sololeveling_* builds of the two test classes (Sorceress and
// Paladin, the classes with test data) is SoloLeveling's 200 (U: a calibration to the reference, not a derived
// number; TestSkillUnitAnchor recomputes it).
const SkillUnit = 2250.0

// DerivedSkillWeights derives the skill weights of plan's build. Unknown class, a build that is not of that class, a
// plan with no damage skill, or a skill the model cannot place is an error naming it.
func (w *Weights) DerivedSkillWeights(m SkillModel, plan SkillPlan) (SkillWeights, error) {
	class := ClassOf(Hero{Class: plan.Class})
	if _, ok := w.Classes[class]; !ok {
		return SkillWeights{}, fmt.Errorf("gearscore: derived skills: unknown class %q", plan.Class)
	}
	bl, ok := w.Builds[plan.Build]
	if !ok {
		return SkillWeights{}, fmt.Errorf("gearscore: derived skills: unknown build %q", plan.Build)
	}
	if bl.Class != class {
		return SkillWeights{}, fmt.Errorf("gearscore: derived skills: build %q is a %s build, plan class is %q", plan.Build, bl.Class, plan.Class)
	}
	names := make([]string, 0, len(plan.Points))
	for n, p := range plan.Points {
		if p > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return SkillWeights{}, fmt.Errorf("gearscore: derived skills: build %q has no skill points", plan.Build)
	}
	tabs := map[string]int{}
	var pages [4]int
	for _, n := range names {
		t, err := m.Tab(class, n)
		if err != nil {
			return SkillWeights{}, fmt.Errorf("gearscore: derived skills: build %q: %w", plan.Build, err)
		}
		if t < 1 || t > 3 {
			return SkillWeights{}, fmt.Errorf("gearscore: derived skills: build %q: skill %q on tab %d", plan.Build, n, t)
		}
		tabs[n] = t
		pages[t] += plan.Points[n]
	}
	sw := SkillWeights{}
	for pg := 1; pg <= 3; pg++ { // most points, the first page wins a tie (the leveler's rule)
		if pages[pg] > pages[sw.TabPage] {
			sw.TabPage = pg
		}
	}
	atk := plan.Attack
	if atk == "" {
		for _, n := range names {
			if _, err := m.Offence(class, n, plan.Points[n], 0); err != nil {
				if errors.Is(err, ErrNoDamage) {
					continue
				}
				return sw, fmt.Errorf("gearscore: derived skills: build %q: %w", plan.Build, err)
			}
			if atk == "" || plan.Points[n] > plan.Points[atk] {
				atk = n
			}
		}
		if atk == "" {
			return sw, fmt.Errorf("gearscore: derived skills: build %q buys no damage skill", plan.Build)
		}
	}
	lvl := plan.Points[atk]
	if lvl < 1 {
		return sw, fmt.Errorf("gearscore: derived skills: build %q: main attack %q has no points", plan.Build, atk)
	}
	syn, err := m.Synergies(class, atk)
	if err != nil {
		return sw, fmt.Errorf("gearscore: derived skills: build %q: %w", plan.Build, err)
	}
	synTab := make([]int, len(syn))
	synPts := 0.0
	for i, s := range syn {
		synPts += float64(plan.Points[s])
		if t, err := m.Tab(class, s); err == nil {
			synTab[i] = t
		} else {
			return sw, fmt.Errorf("gearscore: derived skills: build %q: synergy of %q: %w", plan.Build, atk, err)
		}
	}
	mean := func(p float64) float64 {
		if len(syn) == 0 {
			return 0
		}
		return p / float64(len(syn))
	}
	base, err := m.Offence(class, atk, lvl, mean(synPts))
	if err != nil {
		return sw, fmt.Errorf("gearscore: derived skills: build %q: %w", plan.Build, err)
	}
	if base <= 0 {
		return sw, fmt.Errorf("gearscore: derived skills: build %q: attack %q has no damage at level %d", plan.Build, atk, lvl)
	}
	// gain is the relative offence rise when the attack gains dl levels and the synergies gain dsyn points in total.
	gain := func(dl int, dsyn float64) (float64, error) {
		v, err := m.Offence(class, atk, lvl+dl, mean(synPts+dsyn))
		if err != nil {
			return 0, fmt.Errorf("gearscore: derived skills: build %q: %w", plan.Build, err)
		}
		return v/base - 1, nil
	}
	if sw.GainAll, err = gain(1, float64(len(syn))); err != nil {
		return sw, err
	}
	dl, dsyn := 0, 0.0
	if tabs[atk] == sw.TabPage {
		dl = 1
	}
	for _, t := range synTab {
		if t == sw.TabPage {
			dsyn++
		}
	}
	if sw.GainTab, err = gain(dl, dsyn); err != nil {
		return sw, err
	}
	// One key skill: the mean over the skills the build buys; a skill that adds no damage in the data adds 0 (U: the
	// model has no term for auras, buffs and masteries).
	total := 0.0
	for _, n := range names {
		switch {
		case n == atk:
			g, err := gain(1, 0)
			if err != nil {
				return sw, err
			}
			total += g
		default:
			for _, s := range syn {
				if s == n {
					g, err := gain(0, 1)
					if err != nil {
						return sw, err
					}
					total += g
					break
				}
			}
		}
	}
	sw.GainKey = total / float64(len(names))
	sw.Attack, sw.AttackLevel, sw.SynergyPoints = atk, lvl, mean(synPts)
	// +class skills raises every skill of the hero's class, which is every skill of the plan: the same gain as +all.
	sw.All, sw.Class = SkillUnit*sw.GainAll, SkillUnit*sw.GainAll
	sw.Tab, sw.Key = SkillUnit*sw.GainTab, SkillUnit*sw.GainKey
	for _, v := range []float64{sw.All, sw.Tab, sw.Key} {
		if math.IsNaN(v) || v < 0 {
			return sw, fmt.Errorf("gearscore: derived skills: build %q: weight %v", plan.Build, v)
		}
	}
	return sw, nil
}

// ScoreWithSkills is Score with the four skill weights replaced by sw; every other term is SoloLeveling's.
func (w *Weights) ScoreWithSkills(it Item, h Hero, replaced *Item, sw SkillWeights) (Result, error) {
	return w.score(it, h, replaced, &sw, nil, nil, nil)
}
