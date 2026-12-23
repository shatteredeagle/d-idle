package env

// LevelerTuning holds the leveler's area-schedule switches.
type LevelerTuning struct {
	// FarmSchedule (default 1, off switch): classes without an active level plan v3 farm by the level banded schedule plandata/farmband.json.
	FarmSchedule int
	// GearScore (default 1, bot-decided gear only, owner 2026-12-23; 1 weights score, 2 derived score): equip and shop choose by internal/gearscore (resist-capped, role weights as data) instead of leveler.scoreOf.
	GearScore int
}

func DefaultLevelerTuning() LevelerTuning { return LevelerTuning{FarmSchedule: 1, GearScore: 1} }

func levelerKnobs() []Knob {
	return []Knob{
		{Key: "leveler.gearScore", Label: "Gear score equip choice", Unit: "count", Default: 1, Min: 0, Max: 2, NoHandicap: true,
			Desc: "0: the leveler's equip and shop steps rate items with leveler.scoreOf. 1 (default): SoloLeveling weights: they rate worn and pack items (and vendor stock) with internal/gearscore, a resist-capped weighted sum whose weights are data (weights.json), measured against the hero's resists without the replaced piece. 2: the derived score (skills, attack rate and mana from game data, card gswire; the weights score is logged beside it per decision; the score of a class or build the derivation cannot place is an error naming it). Default 1 since card gsdefault (owner 2026-12-23: ADR 0004 lifted for bot-decided gear only); card slgear, documented in docs/gear-score-equip.md; applies only where the bot decides gear (resource.gearDecisions 1). The human-player lock is unchanged: with resource.gearDecisions 0 the bot never equips or buys gear, whatever this knob says."},
		{Key: "leveler.farmSchedule", Label: "Level banded farm schedule", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default): a class whose level plan v3 row is not active (the default Sorceress) farms Act 1 by the level banded schedule internal/plandata/farmband.json (measured XP: Catacombs from clvl 13 to 21 instead of Burial Grounds, Stony Field, Black Marsh, Dark Wood and Cold Plains); Act 2 and later rows stay as in progression-normal.json. 0 keeps progression-normal.json for Act 1 too. Classes with an active v3 plan are never changed. Card farmsched, docs/research/farm-schedule-2026-12-05.md."},
	}
}
