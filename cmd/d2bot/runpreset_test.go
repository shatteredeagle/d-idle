package main

import (
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
)

func TestRunPresetGear(t *testing.T) {
	t.Setenv("D2BOT_GEAR", "")
	cases := []struct {
		run    string
		preset float64
		bot    bool
	}{{"g1", 0, true}, {"", 0, false}, {"g1", 1, false}, {"", 2, true}}
	for _, c := range cases {
		t.Setenv("D2BOT_RUN", c.run)
		got := withGearPolicy(bot.Config{Tuning: map[string]float64{presetGearKey: c.preset}})
		if (got.Tuning[gearDecisionsKey] == 1) != c.bot || (got.Tuning[pointsDecisionsKey] == 1) != c.bot {
			t.Errorf("run %q preset %v: %v, bot decides %v", c.run, c.preset, got.Tuning, c.bot)
		}
	}
}

func TestRunPresetGearFinalTuning(t *testing.T) {
	t.Setenv("D2BOT_GEAR", "")
	for _, run := range []string{"g1", ""} {
		t.Setenv("D2BOT_RUN", run)
		tu := env.DefaultTuning()
		tu.Resource.GearDecisions, tu.Resource.PointsDecisions = 1, 1
		tu.Bot.PresetGear = 1
		applyRunPresets(&tu)
		want := 0
		if run == "" {
			want = 1 // no marker: the knob is not asked, an explicit 1 (an unlock) stays
		}
		if tu.Resource.GearDecisions != want || tu.Resource.PointsDecisions != want {
			t.Errorf("run %q: %d %d", run, tu.Resource.GearDecisions, tu.Resource.PointsDecisions)
		}
	}
}

func TestRunPresetRepairGate(t *testing.T) {
	defer repairPreset.Store(0)
	cases := []struct {
		run    string
		preset int
		gate   bool
	}{{"g1", 0, false}, {"", 0, true}, {"g1", 1, true}, {"", 2, false}}
	for _, c := range cases {
		t.Setenv("D2BOT_RUN", c.run)
		repairPreset.Store(int64(c.preset))
		if got := repairGated(); got != c.gate {
			t.Errorf("run %q preset %d: gate %v, want %v", c.run, c.preset, got, c.gate)
		}
	}
}
