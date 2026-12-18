package main

import (
	"os"

	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
)

// gearDecisionsKey is the one knob behind the player-only gear policy (docs/gear-policy.md): 0 = the player decides
// equipment (the default), 1 = the bot does (legacy behaviour).
const gearDecisionsKey = apppreset.GearDecisionsKey

// pointsDecisionsKey is the knob behind who spends stat and skill points (docs/points.md): 0 = the player (the default),
// 1 = the bot from its plan table.
const pointsDecisionsKey = apppreset.PointsDecisionsKey

// Run presets (card runswitch): the knobs that decide which play paths a process takes. 0 follows D2BOT_RUN, 1 is the
// app path, 2 the measured-run path (env.PresetApp). Refusals of player orders stay keyed on D2BOT_RUN itself.
const (
	presetGearKey   = "bot.presetGear"
	presetRepairKey = "bot.presetRepair"
)

// applyRunPresets re-reads the presets from the final tuning (config, scenario row, tuning.json), which is built after
// withGearPolicy ran: the repair mode is stored for wireRepair, and an app gear preset takes back the two keys the
// run marker laid. Call it once the tuner exists, before the stack is wired.
func applyRunPresets(t *env.Tuning) {
	repairPreset.Store(int64(t.Bot.PresetRepair))
	if t.Bot.PresetGear == 1 && os.Getenv("D2BOT_RUN") != "" && os.Getenv("D2BOT_GEAR") != "bot" {
		t.Resource.GearDecisions, t.Resource.PointsDecisions = 0, 0
	}
}

// withGearPolicy lays gear.decisions = bot and points.decisions = bot under cfg when the process is a measured or drill
// run (D2BOT_RUN is set, unless bot.presetGear says otherwise) or D2BOT_GEAR=bot says so, so gates, soaks and drills keep the old equip, swap, buy and
// spend-the-points paths. An explicit tuning key of the config wins, per key. A copy: cfg.Tuning is not changed.
func withGearPolicy(cfg bot.Config) bot.Config {
	repairPreset.Store(int64(cfg.Tuning[presetRepairKey]))
	botGears := !env.PresetApp(int(cfg.Tuning[presetGearKey]), os.Getenv("D2BOT_RUN") != "")
	if !botGears && os.Getenv("D2BOT_GEAR") != "bot" {
		return cfg
	}
	m := make(map[string]float64, len(cfg.Tuning)+2)
	for k, v := range cfg.Tuning {
		m[k] = v
	}
	for _, k := range []string{gearDecisionsKey, pointsDecisionsKey} {
		if _, set := m[k]; !set {
			m[k] = 1
		}
	}
	cfg.Tuning = m
	return cfg
}
