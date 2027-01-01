package combat

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
)

// dangerTables is the loaded data of the score; nil members until SetTables ran with a DB (the score then stays unknown
// and the old rules decide).
var dangerTables DangerTables

func setDangerTables(db *data.DB) {
	dangerTables = DangerTables{}
	if db == nil {
		return
	}
	dangerTables.DmgPct = func(d d2.Difficulty, mlvl int) (int, bool) {
		if len(db.MonLevels) == 0 {
			return 0, false
		}
		row := db.MonLevelRow(min(max(mlvl, 0), len(db.MonLevels)-1))
		if row == nil || d < 0 || int(d) > 2 {
			return 0, false
		}
		return row.DM[d], true
	}
	dangerTables.AreaMLvl = func(area int, d d2.Difficulty) (int, bool) {
		a := db.AreaByID(area)
		if a == nil || d < 0 || int(d) > 2 || a.MonLvl[d] <= 0 {
			return 0, false
		}
		return a.MonLvl[d], true
	}
}

// DangerParamsOf reads the knobs.
func DangerParamsOf(t env.CombatTuning) DangerParams {
	pr := DangerParams{
		HorizonSec: float64(t.DangerHorizonMs) / 1000, HitSec: float64(t.DangerHitMs) / 1000,
		HitChance: float64(t.DangerHitChance) / 100, EliteMult: float64(t.DangerEliteMult) / 100,
		MeleeReach: float64(t.DangerMeleeReach), RangedReach: float64(t.DangerRangedReach), RunsByAI: t.RunsByAI != 0,
	}
	return pr
}
