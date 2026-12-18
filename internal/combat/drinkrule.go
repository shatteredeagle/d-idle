package combat

import (
	"fmt"

	"d2lod-bot/internal/env"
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
