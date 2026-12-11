package main

import (
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/api"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
)

// Owner decision 2026-12-10: a dashboard edit beats an earned automation's knob; the automation fills only the keys the
// player did not set. Real gate and real automationPost, two builds (profiles) standing for two heroes.
func TestAutomationDashboardEditWins(t *testing.T) {
	for _, profile := range []string{"optimal", "relaxed"} {
		g := gateAt(t, t.TempDir(), "Anna", nil)
		if _, err := g.Observe(baal(true, true), false, time.Now()); err != nil {
			t.Fatal(err)
		}
		cfg := withPlayerTuning(bot.Config{Profile: profile}, ladderOptions{on: true, overlayDir: "/ov"})
		path := filepath.Join(t.TempDir(), "tuning.json")
		build := func() (*bot.Tuner, *env.Tuning) {
			var tune env.Tuning
			tn, err := bot.NewTunerAuto(&tune, cfg, path, automationPost(g, cfg), ladderPost(ladderOptions{on: true}))
			if err != nil {
				t.Fatal(err)
			}
			return tn, &tune
		}
		tn, tune := build()
		if tune.Quests.AutoGapMin != 10 || tune.Quests.AutoAll != 1 {
			t.Fatalf("%s: automation not applied: %+v", profile, tune.Quests)
		}
		gap := 45.0
		if err := tn.Edit(api.TuneEdit{Overrides: map[string]*float64{"quests.autoGapMin": &gap}}); err != nil {
			t.Fatal(err)
		}
		if tune.Quests.AutoGapMin != 45 || tune.Quests.AutoAll != 1 {
			t.Errorf("%s: dashboard edit lost or automation dropped: %+v", profile, tune.Quests)
		}
		if _, tune2 := build(); tune2.Quests.AutoGapMin != 45 || tune2.Quests.AutoDayCap != 24 {
			t.Errorf("%s: after restart: %+v", profile, tune2.Quests)
		}
	}
}
