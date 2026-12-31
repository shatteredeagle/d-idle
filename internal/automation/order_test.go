package automation_test

import (
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/api"
	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/quest"
)

// The shipped catalog through the real Tuner: an automation fills a knob nobody set, a dashboard edit beats it (owner
// decision 2026-12-10), and the next knob of the same automation still applies. Two heroes, separate switches.
func TestShippedAutomationYieldsToDashboard(t *testing.T) {
	cat, err := automation.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	ms := &quest.MapSource{Ev: quest.EvSave}
	ms.Set(0, quest.AndarielQuest, 0x0002) // quest auto-start is earned at the Andariel kill (ADR 0040)
	for _, hero := range []string{"Anna", "Bea"} {
		dir := t.TempDir()
		g := automation.NewGate(cat, &automation.Ledger{Path: filepath.Join(dir, automation.LedgerFile)}, func() string { return hero }, "", nil)
		if _, err := g.Observe(quest.NewReader(ms), false, time.Now()); err != nil {
			t.Fatal(err)
		}
		auto := func(tt *env.Tuning, playerSet func(string) bool) {
			for k, v := range g.Knobs() {
				if !playerSet(k) {
					_ = bot.ApplyOverrides(tt, map[string]float64{k: v})
				}
			}
		}
		var tune env.Tuning
		tn, err := bot.NewTunerAuto(&tune, bot.Config{}, filepath.Join(dir, "tuning.json"), auto)
		if err != nil {
			t.Fatal(err)
		}
		if tune.Quests.AutoGapMin != 10 {
			t.Fatalf("%s: automation not applied: %+v", hero, tune.Quests)
		}
		v := 60.0
		if err := tn.Edit(api.TuneEdit{Overrides: map[string]*float64{"quests.autoGapMin": &v}}); err != nil {
			t.Fatal(err)
		}
		if tune.Quests.AutoGapMin != 60 || tune.Quests.AutoDayCap != 24 {
			t.Errorf("%s: %+v", hero, tune.Quests)
		}
	}
}
