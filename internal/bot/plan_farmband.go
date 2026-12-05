package bot

import (
	"fmt"

	"d2lod-bot/internal/plandata"
)

// ApplyFarmBand gives every class that has no active level plan v3 steps in a difficulty the steps of the level banded
// schedule (plandata/farmband.json, knob leveler.farmSchedule). A class with v3 steps keeps them. A band that needs a flag
// the picker cannot see (summoner_done) is left out, and so is a lowGold band; both stay in the table for its own reader.
func (p *Plan) ApplyFarmBand() error {
	fb, err := plandata.LoadFarmBand()
	if err != nil {
		return err
	}
	for diff, fams := range fb.Difficulties {
		if p.ClassSteps[diff] == nil {
			p.ClassSteps[diff] = map[string][]Step{}
		}
		for fam := range fams {
			for _, class := range fb.Families[fam] {
				if _, active := p.ClassSteps[diff][class]; active {
					continue
				}
				bands, err := fb.Bands(diff, class)
				if err != nil {
					return err
				}
				var steps []Step
				for _, b := range bands {
					if b.LowGold || len(b.Needs) > 0 {
						continue
					}
					for _, a := range b.Areas {
						steps = append(steps, Step{Area: a, Name: p.Areas[a].Name, EnterLvl: b.MinLevel, LeaveLvl: b.MaxLevel,
							KitLvl: b.KitLevel, Farm: true, Purpose: fmt.Sprintf("farm band %s: %s", b.ID, b.Why)})
					}
				}
				p.ClassSteps[diff][class] = steps
			}
		}
	}
	return nil
}
