package gearscore

import (
	"fmt"
	"math"
)

// Derived mana terms (card gsmana, study docs/research/gearscore-derivation-2026-12-23.md section 3, row "Mana, energy,
// mana recovery"). SoloLeveling weighs max mana 0.5, energy as max mana, per-level mana, mana recovery 2.2 (caster) or
// 2 and the mana_heavy idea with flat constants. Here the worth of mana is the extra uses of the main attack it buys: a
// stretch of play (the window) demands ManaPerUse x uses of mana at the attack's rate (the derived rate path gives the
// seconds per use); the build supplies its pool, the natural regeneration over the window, the mana potions of the belt
// and the mana taken back per kill. While supply is below demand every extra mana is extra casts; once supply covers
// the window mana is not binding and the term is zero. Like the skill and rate terms this is a SEPARATE path:
// Weights.Score is unchanged, nothing in the bot calls it yet, there is no mana_heavy flag, and the data is injected
// (ManaModel) because this hero package must not import internal/power or internal/reach (coordinator decision
// 2026-12-23, option a).

// ManaModel is the mana data the derivation reads. The class is the code or name of the build's class.
type ManaModel interface {
	// ManaPerUse is the mana of one use of the skill at the level. An unknown class, skill or level is an error naming it.
	ManaPerUse(class, skill string, level int) (float64, error)
	// Pool is the character's max mana at the level with energyPoints stat points put into energy on top of the class
	// start (gear is not in it).
	Pool(class string, charLevel, energyPoints int) (float64, error)
	// PerEnergy is the mana one point of energy gives (the class's rate).
	PerEnergy(class string) (float64, error)
	// RegenPerSec is the natural mana regeneration of a pool with no recovery bonus, per second.
	RegenPerSec(class string, pool float64) (float64, error)
	// PotionMana is the mana one mana potion of the belt restores.
	PotionMana(class string) (float64, error)
}

// ManaPlan is the build's mana situation.
type ManaPlan struct {
	Class       string
	Build       string
	Attack      string // main attack; required
	AttackLevel int    // points in it; required
	CharLevel   int
	EnergyPts   int         // stat points in energy
	Rates       RateWeights // DerivedRateWeights of the same attack: BaseTicks is the use time
	// The stretch of play the mana has to last (a trip between refills): its length in seconds, the kills in it, and
	// the mana potions carried into it.
	WindowSeconds float64
	Kills         int
	ManaPotions   int
	// Worn from the other slots (the piece scored is not part of it).
	HaveMana, HaveRecovery int
}

// StatManaAfterKill is the item stat id of mana after each kill (item_manaafterkill, ItemStatCost row 138, read into
// Item.ManaAfterKill by the caller's stat mapping; U: id from the known D2 stat list, not read from the table here).
const StatManaAfterKill = 138

// TicksPerSecond is the game's frame rate (V: the 25 frames per second of the animation tables).
const TicksPerSecond = 25.0

// ManaWeights is the derived worth of mana of one build.
type ManaWeights struct {
	Attack      string
	PerUse      float64 // mana of one use
	Seconds     float64 // seconds per use at the worn rate
	Demand      float64 // mana the attack uses over the window
	Supply      float64 // mana the build has over the window: pool, regen, potions
	Pool        float64
	Regen       float64 // natural regeneration per second at 0 percent recovery
	PerEnergy   float64
	PotionMana  float64
	Window      float64
	Kills       int
	Level       int
	HaveRecover int
}

// Binding is true while the build cannot sustain the main attack over the window.
func (mw ManaWeights) Binding() bool { return mw.Supply < mw.Demand }

// ManaUnit is the score a full window of the attack (all of its mana) is worth: the one anchor of the derivation. It
// is set so that the median worth of +40 max mana over the shipped sololeveling_* builds of the two test classes
// (Sorceress, Paladin) is SoloLeveling's 0.5 per point times 40 = 20 (U: a calibration to the reference, not a
// derived number; TestManaUnitAnchor recomputes it).
const ManaUnit = 700.0

// DerivedManaWeights derives the mana weights of plan's build. Unknown class, a build that is not of that class, a
// missing attack, window or rate, or a skill, class or level the model cannot place is an error naming it.
func (w *Weights) DerivedManaWeights(m ManaModel, plan ManaPlan) (ManaWeights, error) {
	class := ClassOf(Hero{Class: plan.Class})
	if _, ok := w.Classes[class]; !ok {
		return ManaWeights{}, fmt.Errorf("gearscore: derived mana: unknown class %q", plan.Class)
	}
	bl, ok := w.Builds[plan.Build]
	if !ok {
		return ManaWeights{}, fmt.Errorf("gearscore: derived mana: unknown build %q", plan.Build)
	}
	if bl.Class != class {
		return ManaWeights{}, fmt.Errorf("gearscore: derived mana: build %q is a %s build, plan class is %q", plan.Build, bl.Class, plan.Class)
	}
	bad := func(f string, a ...any) (ManaWeights, error) {
		return ManaWeights{}, fmt.Errorf("gearscore: derived mana: build %q: %s", plan.Build, fmt.Sprintf(f, a...))
	}
	switch {
	case plan.Attack == "":
		return bad("no main attack")
	case plan.AttackLevel < 1:
		return bad("main attack %q has no points", plan.Attack)
	case plan.CharLevel < 1:
		return bad("character level %d", plan.CharLevel)
	case plan.WindowSeconds <= 0 || plan.Kills < 0 || plan.ManaPotions < 0 || plan.EnergyPts < 0 || plan.HaveMana < 0 || plan.HaveRecovery < 0:
		return bad("window %v s, kills %d, potions %d, energy %d, worn mana %d recovery %d", plan.WindowSeconds, plan.Kills, plan.ManaPotions, plan.EnergyPts, plan.HaveMana, plan.HaveRecovery)
	case plan.Rates.Attack != plan.Attack || plan.Rates.BaseTicks < 1:
		return bad("rate weights are of attack %q (%d ticks), plan attack is %q", plan.Rates.Attack, plan.Rates.BaseTicks, plan.Attack)
	}
	mw := ManaWeights{Attack: plan.Attack, Seconds: float64(plan.Rates.BaseTicks) / TicksPerSecond, Window: plan.WindowSeconds,
		Kills: plan.Kills, Level: plan.CharLevel, HaveRecover: plan.HaveRecovery}
	var err error
	if mw.PerUse, err = m.ManaPerUse(plan.Class, plan.Attack, plan.AttackLevel); err != nil {
		return bad("%v", err)
	}
	if mw.PerUse < 0 || math.IsNaN(mw.PerUse) {
		return bad("attack %q costs %v mana", plan.Attack, mw.PerUse)
	}
	pool, err := m.Pool(plan.Class, plan.CharLevel, plan.EnergyPts)
	if err != nil {
		return bad("%v", err)
	}
	if mw.PerEnergy, err = m.PerEnergy(plan.Class); err != nil {
		return bad("%v", err)
	}
	if mw.PotionMana, err = m.PotionMana(plan.Class); err != nil {
		return bad("%v", err)
	}
	mw.Pool = pool + float64(plan.HaveMana)
	if mw.Regen, err = m.RegenPerSec(plan.Class, mw.Pool); err != nil {
		return bad("%v", err)
	}
	if pool <= 0 || mw.Regen < 0 || mw.PerEnergy < 0 || mw.PotionMana < 0 {
		return bad("pool %v regen %v energy %v potion %v", pool, mw.Regen, mw.PerEnergy, mw.PotionMana)
	}
	mw.Demand = mw.PerUse / mw.Seconds * plan.WindowSeconds
	mw.Supply = mw.Pool + mw.Regen*(1+float64(plan.HaveRecovery)/100)*plan.WindowSeconds + float64(plan.ManaPotions)*mw.PotionMana
	return mw, nil
}

// ColumnValue is the worth of one belt column of mana potions (four): report only, the belt term of the score is
// shared with life potions and stays SoloLeveling's.
func (mw ManaWeights) ColumnValue() float64 {
	return mw.worth(4 * mw.PotionMana)
}

// worth is ManaUnit times the share of the window's demand that dS more (or, negative, less) supply covers.
func (mw ManaWeights) worth(dS float64) float64 {
	if mw.Demand <= 0 {
		return 0 // a free attack: mana is never binding
	}
	return ManaUnit * (min(mw.Supply+dS, mw.Demand) - min(mw.Supply, mw.Demand)) / mw.Demand
}

// Value is the score of an item's mana terms: max mana, energy (at the class rate), per-level mana (stat 217, 1/2048
// per level), mana recovery (a share of the natural regeneration over the window) and mana after each kill (times the
// kills of the window). Zero once the supply already covers the demand, and what the item takes away is lost the same
// way.
func (mw ManaWeights) Value(it Item) float64 {
	dS := float64(it.Mana) + float64(it.Energy)*mw.PerEnergy + float64(it.ManaPerLevel)*float64(mw.Level)/2048 +
		mw.Regen*float64(it.ManaRegen)/100*mw.Window + float64(it.ManaAfterKill)*float64(mw.Kills)
	return mw.worth(dS)
}

// ScoreWithMana is Score with the max mana and mana recovery terms replaced by the derived worth (and energy,
// per-level mana and mana after kill added); every other term is SoloLeveling's.
func (w *Weights) ScoreWithMana(it Item, h Hero, replaced *Item, mw ManaWeights) (Result, error) {
	return w.score(it, h, replaced, nil, nil, &mw, nil)
}
