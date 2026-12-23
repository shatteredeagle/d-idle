package gearscore

import (
	"errors"
	"fmt"
)

// Derived defensive terms (card gsderivedef, study docs/research/gearscore-derivation-2026-12-23.md section 3, rows
// "Life", "Resists", "Defence, block" and "Belt size"). SoloLeveling weighs life 0.5, defence 0.05, block 2, the four
// resists 3/1.5/3/1 and a belt column 6.2 with flat constants. Here the worth of those stats is the change in the
// survival margin they cause (MarginProvider.ItemMargin, card gsmargin) times one calibration unit. Like the skill, rate
// and mana terms this is a SEPARATE path: Weights.Score is unchanged, nothing in the bot calls it, and the margin comes
// from an injected provider because this hero package must not import internal/power (coordinator decision 2026-12-23,
// option a). The resist cap stays ours (difficulty aware, in the provider's hero state); SoloLeveling's 175 is not used.
// Not in this path: life regeneration and leech (Sustain), still SoloLeveling's constants in Score.

// ErrNoMargin is returned by every derived defensive call made without a MarginProvider: the derivation has no hand
// constant to fall back on, so a missing provider is an error, never a silent default.
var ErrNoMargin = errors.New("gearscore: derived defence: no MarginProvider supplied (the terms have no flat fallback)")

// DefenseUnit is the score one unit of survival margin is worth: the one anchor of this derivation. It is set so that
// the middle of the worth of +40 life of the two test classes (Sorceress, Paladin) under the test margin model is
// SoloLeveling's 0.5 per point times 40 = 20 (U: a calibration to the reference, not a derived number; the real
// provider has its own margin units and needs its own anchor, TestDefenseUnitAnchor recomputes this one).
const DefenseUnit = 196.7

// DefenseWeights is the derived worth of the defensive stats of one build.
type DefenseWeights struct {
	Build string
	Unit  float64 // score per unit of margin
	mp    MarginProvider
}

// DerivedDefenseWeights prepares the defensive derivation of a build. A nil provider, an unknown class, a build that
// is not of that class or a unit that is not positive is an error naming it.
func (w *Weights) DerivedDefenseWeights(mp MarginProvider, class, build string, unit float64) (DefenseWeights, error) {
	if mp == nil {
		return DefenseWeights{}, ErrNoMargin
	}
	c := ClassOf(Hero{Class: class})
	if _, ok := w.Classes[c]; !ok {
		return DefenseWeights{}, fmt.Errorf("gearscore: derived defence: unknown class %q", class)
	}
	bl, ok := w.Builds[build]
	if !ok {
		return DefenseWeights{}, fmt.Errorf("gearscore: derived defence: unknown build %q", build)
	}
	if bl.Class != c {
		return DefenseWeights{}, fmt.Errorf("gearscore: derived defence: build %q is a %s build, class is %q", build, bl.Class, class)
	}
	if !(unit > 0) {
		return DefenseWeights{}, fmt.Errorf("gearscore: derived defence: build %q: unit %v is not positive", build, unit)
	}
	return DefenseWeights{Build: build, Unit: unit, mp: mp}, nil
}

// defensiveOnly keeps the stats this path owns, so the margin of the swap is that of the defensive terms alone.
func defensiveOnly(it *Item) *Item {
	if it == nil {
		return nil
	}
	return &Item{Slot: it.Slot, Life: it.Life, Defense: it.Defense, Block: it.Block, Resist: it.Resist, BeltColumns: it.BeltColumns}
}

// Value is the score of the defensive stats of it worn by h in place of worn (nil: empty slot): the margin the swap
// adds, times the unit. The piece worn gets 0 against itself, so Score(a) and Score(b) for one hero and slot compare.
func (dw DefenseWeights) Value(h Hero, it Item, worn *Item) (float64, error) {
	if dw.mp == nil {
		return 0, ErrNoMargin
	}
	if h.Build != "" && dw.Build != "" && h.Build != dw.Build {
		return 0, fmt.Errorf("gearscore: derived defence: weights of build %q used for a hero of build %q", dw.Build, h.Build)
	}
	m, err := dw.mp.ItemMargin(h, *defensiveOnly(&it), defensiveOnly(worn))
	if err != nil {
		return 0, fmt.Errorf("gearscore: derived defence: build %q: %w", dw.Build, err)
	}
	return dw.Unit * m, nil
}

// ScoreWithDefense is Score with the life, defence, block, belt column and resist terms replaced by the derived worth;
// every other term is SoloLeveling's.
func (w *Weights) ScoreWithDefense(it Item, h Hero, replaced *Item, dw DefenseWeights) (Result, error) {
	return w.score(it, h, replaced, nil, nil, nil, &dw)
}
