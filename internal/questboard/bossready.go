package questboard

import (
	"strings"

	"d2lod-bot/internal/plandata"
)

// BossReady is the additive readiness block of a boss row of GET /api/quests: the class row of plandata.BossLevels (ADR
// 0011 floors, recalibrated 2026-11-24) next to the hero's clvl, with and without a living merc. Gap is the levels still
// to go to the recommended level (0 once reached), never negative. There is no resist floor in the source table, so none
// is served.
type BossReady struct {
	Level           int `json:"level"`
	Recommended     int `json:"recommended"`
	RecommendedMerc int `json:"recommendedMerc"`
	Floor           int `json:"floor"`
	FloorMerc       int `json:"floorMerc"`
	Gap             int `json:"gap"`
	GapMerc         int `json:"gapMerc"`
}

// bossReadyOf builds the block for boss (a plandata gate name) and class; nil when the class or level is unknown or the
// boss has no level table: the field is then absent, never a guess.
func bossReadyOf(boss, class string, level int) *BossReady {
	if boss == "" || class == "" || level <= 0 {
		return nil
	}
	r, err := plandata.BossLevels(boss, strings.ToLower(class))
	if err != nil {
		return nil
	}
	gap := func(rec int) int {
		if rec > level {
			return rec - level
		}
		return 0
	}
	return &BossReady{Level: level, Recommended: r.Recommended, RecommendedMerc: r.RecommendedMerc, Floor: r.Floor, FloorMerc: r.FloorMerc,
		Gap: gap(r.Recommended), GapMerc: gap(r.RecommendedMerc)}
}
