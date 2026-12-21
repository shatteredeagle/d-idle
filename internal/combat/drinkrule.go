package combat

import (
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

// DrinkRule is a profile's override of the potion lines (card sldrink): the life and mana percent below which a
// healing or mana potion is drunk. A zero field keeps the knob (combat.drinkLifePct, combat.drinkManaPct), so a
// profile without the block plays exactly as before. Source is required when a field is set.
type DrinkRule struct {
	LifePct int    `json:"lifePct,omitempty"`
	ManaPct int    `json:"manaPct,omitempty"`
	Source  string `json:"source,omitempty"`
}

// apply returns t with the rule's non-zero fields in place of the knobs.
func (r *DrinkRule) apply(t env.CombatTuning) env.CombatTuning {
	if r == nil {
		return t
	}
	if r.LifePct > 0 {
		t.DrinkLifePct = r.LifePct
	}
	if r.ManaPct > 0 {
		t.DrinkManaPct = r.ManaPct
	}
	return t
}

func (r *DrinkRule) check() error {
	switch {
	case r.LifePct < 0 || r.LifePct > 90 || r.ManaPct < 0 || r.ManaPct > 90:
		return fmt.Errorf("drink lifePct or manaPct out of range 0..90")
	case (r.LifePct > 0 || r.ManaPct > 0) && !validSource(r.Source):
		return fmt.Errorf("drink needs a source tag (V, S or U)")
	}
	return nil
}

// validateDrink checks the rows at load time: an error names the profile.
func validateDrink(ps []Profile) error {
	for i := range ps {
		if r := ps[i].Drink; r != nil {
			if err := r.check(); err != nil {
				return fmt.Errorf("profile %q: %w", ps[i].ProfileID(), err)
			}
		}
	}
	return nil
}

// DrinkRead is the drink lines one consumer reads for a profile today (card linesgold, a record, not a rule). Zero
// means the consumer does not read that line.
type DrinkRead struct {
	Purpose           string
	Life, Rejuv, Mana int
}

// DrinkReads lists, for one class and build, the three drink lines each consumer reads, under a purpose name. Two
// read paths exist (V, E10 correction 1): the profile path, where the profile's drink row is applied over the knobs
// (fighter, guard, fighter-resource), and the knob path, where the Runner reads the knobs through resource.FromEnv
// and env.CombatTuning without the row (runner-safety, resource-need, invariants, autopsy, drill-retreat). An
// unknown class or build is an error naming it, never the Sorceress.
func DrinkReads(c d2.Class, id Build, base env.CombatTuning) ([]DrinkRead, error) {
	pr, err := LookupProfile(c, id)
	if err != nil {
		return nil, err
	}
	prof := pr.Drink.apply(base) // Fighter.tune, fighter.go
	run := resource.FromEnv(env.Tuning{Combat: base})
	fres := resource.FromEnv(env.Tuning{Combat: prof}) // Fighter.rtune and resInput, combat/resource.go
	return []DrinkRead{
		{"fighter", prof.DrinkLifePct, prof.DrinkRejuvPct, 0},
		{"guard", prof.DrinkLifePct, prof.DrinkRejuvPct, 0}, // fighter.go sets DrinkManaPct 0 for Decide: mana is the resource policy's call
		{"fighter-resource", fres.DrinkLifePct, fres.DrinkRejuvPct, fres.DrinkManaPct},
		{"runner-safety", run.DrinkLifePct, run.DrinkRejuvPct, run.DrinkManaPct},
		{"resource-need", run.DrinkLifePct, run.DrinkRejuvPct, run.DrinkManaPct},
		{"invariants", base.DrinkLifePct, 0, 0},
		{"autopsy", base.DrinkLifePct, 0, 0},
		{"drill-retreat", base.DrinkLifePct, 0, 0},
	}, nil
}
