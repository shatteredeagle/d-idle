package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/effcfg"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/scenario"
)

// The layer merge exists in three places: effcfg (applyLayers), cmd/d2bot (withPlayerTuning, withGearPolicy) and the
// bot's Tuner. This test feeds the same inputs to effcfg and to the real d2bot path (the one d2dbackend.go runs) and
// requires the same final tuning, knob by knob. Each case is one way a run gets its config (docs/process/effective-config.md,
// "effcfg versus the bot").
func TestMergeSitesAgree(t *testing.T) {
	scs, err := scenario.LoadDir(filepath.Join("..", "..", "tools", "provingground", "scenarios"))
	if err != nil {
		t.Fatal(err)
	}
	type tc struct {
		name    string
		mode    string
		row     string
		cfg     map[string]float64 // config file tuning
		saved   map[string]float64 // tuning.json overrides (a dashboard edit, the per-character file, or the lab runner's row knobs)
		scen    string             // D2SCEN_KNOBS
		measure bool               // D2BOT_RUN set
		noState bool               // effcfg is not given --state: the row and env knobs come from the scenario row itself
	}
	cases := []tc{
		{name: "app preset", mode: effcfg.ModeApp},
		{name: "app, config file over preset", mode: effcfg.ModeApp, cfg: map[string]float64{"items.ladderRunewords": 0, "quests.autoGapMin": 11}},
		{name: "app, saved edit over preset and config", mode: effcfg.ModeApp, cfg: map[string]float64{"quests.autoGapMin": 11}, saved: map[string]float64{"quests.autoGapMin": 9, "items.ladderRunewords": 0}},
		{name: "lab default", mode: effcfg.ModeLab, measure: true},
		{name: "lab, config file over measured policy", mode: effcfg.ModeLab, measure: true, cfg: map[string]float64{"resource.gearDecisions": 0}},
		{name: "scenario row", mode: effcfg.ModeScenario, row: "agency.plan-matches-profile", measure: true},
		{name: "scenario row, env knobs", mode: effcfg.ModeScenario, row: "agency.plan-matches-profile", measure: true, scen: "quests.autoGapMin=77"},
		{name: "scenario row over a config file key", mode: effcfg.ModeScenario, row: "agency.plan-matches-profile", measure: true, cfg: map[string]float64{"resource.pointsDecisions": 0}},
		{name: "scenario row over a config file key, no --state", mode: effcfg.ModeScenario, row: "agency.plan-matches-profile", measure: true, cfg: map[string]float64{"resource.pointsDecisions": 0}, noState: true},
		{name: "env knobs over a config file key, no --state", mode: effcfg.ModeScenario, row: "agency.plan-matches-profile", measure: true, scen: "quests.autoGapMin=77", cfg: map[string]float64{"quests.autoGapMin": 5}, noState: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			run := ""
			if c.measure {
				run = "x"
			}
			t.Setenv("D2BOT_RUN", run)
			t.Setenv("D2BOT_GEAR", "")
			t.Setenv("D2SCEN_KNOBS", c.scen)
			dir := t.TempDir()
			cfgPath := ""
			if c.cfg != nil {
				b, _ := json.Marshal(map[string]any{"tuning": c.cfg})
				cfgPath = filepath.Join(dir, "cfg.json")
				if err := os.WriteFile(cfgPath, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			state := t.TempDir()
			saved := map[string]float64{}
			for k, v := range c.saved {
				saved[k] = v
			}
			var rowKnobs map[string]any
			if c.mode == effcfg.ModeScenario {
				su, err := scenario.BuildSetup(findScen(t, scs, c.row), "Sorceress", 1)
				if err != nil {
					t.Fatal(err)
				}
				rowKnobs = scenario.EnvKnobs(su.Tuning, c.scen) // what cmd/d2scenario writeBoardAndTuning writes
			} else if c.scen != "" {
				rowKnobs = scenario.EnvKnobs(nil, c.scen)
			}
			for k, v := range rowKnobs {
				saved[k] = v.(float64)
			}
			if len(saved) > 0 {
				b, _ := json.Marshal(map[string]any{"version": 1, "data": map[string]any{"overrides": saved}})
				if err := os.WriteFile(filepath.Join(state, "tuning.json"), b, 0o644); err != nil {
					t.Fatal(err)
				}
			}

			in := effcfg.Input{Mode: c.mode, Row: c.row, Repo: "../..", Scenarios: scs, ConfigFile: cfgPath}
			if len(saved) > 0 && c.mode == effcfg.ModeApp {
				in.StateDir = state
			}
			if c.mode != effcfg.ModeApp {
				if !c.noState {
					in.StateDir = state // the runner's row knobs are the saved file
				}
				in.Getenv = func(k string) string { return map[string]string{"D2BOT_RUN": run, "D2SCEN_KNOBS": c.scen}[k] }
			}
			dump, err := effcfg.Resolve(in)
			if err != nil {
				t.Fatal(err)
			}

			cfg := bot.Config{}
			if cfgPath != "" {
				b, _ := os.ReadFile(cfgPath)
				if cfg, err = bot.ParseConfig(b); err != nil {
					t.Fatal(err)
				}
			}
			if c.mode == effcfg.ModeApp {
				cfg = withPlayerTuning(cfg, ladderOptions{on: true, overlayDir: "/ov"})
			}
			cfg = withGearPolicy(cfg)
			tune, _, err := cfg.BuildTuning()
			if err != nil {
				t.Fatal(err)
			}
			tn, err := bot.NewTuner(&tune, cfg, filepath.Join(state, "tuning.json"))
			if err != nil {
				t.Fatal(err)
			}
			_ = tn
			for _, k := range env.Knobs() {
				got, err := bot.GetKnob(&tune, k)
				if err != nil {
					t.Fatal(err)
				}
				if want := dump.Knobs[k.Key]; got != want.Value {
					t.Errorf("knob %s: the bot builds %v, effcfg says %v (layer %s)", k.Key, got, want.Value, want.Source)
				}
			}
		})
	}
}

func findScen(t *testing.T, all []scenario.Scenario, id string) scenario.Scenario {
	t.Helper()
	for _, s := range all {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no scenario row %q", id)
	return scenario.Scenario{}
}
