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
	if t.DangerHitClass != 0 {
		pr.HitSecOf = HitSecOfFamily
	}
	return pr
}

// chickenLifeOf is the life at which the chicken line fires for the hero's difficulty.
func chickenLifeOf(p *d2.Player, t env.CombatTuning) int {
	c := t.ChickenPct
	if p.Difficulty == d2.Hell {
		c = t.ChickenHellPct
	}
	return p.MaxLife * c / 100
}

// dangerDecide is the danger part of decideBase: ok is false when the score has nothing to say (knob off, no data, not
// in a fight, score below the early drink line) and the crowd and life rules go on unchanged.
//
//	score >= leave line:  drink if a potion is ready (and life is at or below the drink ceiling), else the portal when a
//	                      cast is not too exposed, else a step away when one exists; else the old rules (fight in place)
//	score >= drink line:  a healing potion early, when one is ready and life is at or below the ceiling
func dangerDecide(in SafetyInput, lp int, heal, rejuv bool) (SafetyAction, bool) {
	t := in.Tune
	if t.DangerScore == 0 || !in.Danger.Known || !in.InFight || in.Staged {
		return SafetyNone, false
	}
	score := int(in.Danger.Score * 100)
	drink := func() (SafetyAction, bool) {
		if lp > t.DangerDrinkMaxPct {
			return SafetyNone, false
		}
		switch {
		case heal && in.HealReady:
			return DrinkLife, true
		case rejuv && in.RejuvReady && lp < t.DrinkLifePct:
			return DrinkRejuv, true
		}
		return SafetyNone, false
	}
	switch {
	case score >= t.DangerLeaveAt:
		if a, ok := drink(); ok {
			return a, true
		}
		if blocked, _ := in.castBlocked(); in.HasPortal && !blocked {
			return TownPortal, true
		}
		if in.CanRetreat {
			return CrowdRetreat, true
		}
	case score >= t.DangerDrinkAt:
		return drink()
	}
	return SafetyNone, false
}
