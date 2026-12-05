package env

// LevelerTuning holds the leveler's area-schedule switches.
type LevelerTuning struct {
	// FarmSchedule 1: classes without an active level plan v3 farm by the level banded schedule plandata/farmband.json.
	FarmSchedule int
}

func DefaultLevelerTuning() LevelerTuning { return LevelerTuning{} }

func levelerKnobs() []Knob {
	return []Knob{
		{Key: "leveler.farmSchedule", Label: "Level banded farm schedule", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: a class whose level plan v3 row is not active (the default Sorceress) farms by internal/plandata/farmband.json, which sends a caster from clvl 13 to the Catacombs instead of Burial Grounds, Stony Field, Black Marsh, Dark Wood and Cold Plains, then to Act 2 fields; classes with an active v3 plan are never changed. 0 (default) keeps progression-normal.json. Card farmsched, docs/research/farm-schedule-2026-12-05.md, ledger row data/darklaunch/leveler.farmSchedule.json."},
	}
}
