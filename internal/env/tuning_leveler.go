package env

// LevelerTuning holds the leveler's area-schedule switches.
type LevelerTuning struct {
	// FarmSchedule (default 1, off switch): classes without an active level plan v3 farm by the level banded schedule plandata/farmband.json.
	FarmSchedule int
}

func DefaultLevelerTuning() LevelerTuning { return LevelerTuning{FarmSchedule: 1} }

func levelerKnobs() []Knob {
	return []Knob{
		{Key: "leveler.farmSchedule", Label: "Level banded farm schedule", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default): a class whose level plan v3 row is not active (the default Sorceress) farms Act 1 by the level banded schedule internal/plandata/farmband.json (measured XP: Catacombs from clvl 13 to 21 instead of Burial Grounds, Stony Field, Black Marsh, Dark Wood and Cold Plains); Act 2 and later rows stay as in progression-normal.json. 0 keeps progression-normal.json for Act 1 too. Classes with an active v3 plan are never changed. Card farmsched, docs/research/farm-schedule-2026-12-05.md."},
	}
}
