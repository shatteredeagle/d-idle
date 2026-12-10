package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/charsel"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/playcap"
)

// Two heroes with saved state, the real swap (supervisor side) and the constructors the next child runs at start
// (tuner, automation gate, play-time cap): the new hero's own tuning loads, nothing panics, no goroutine is left.
func TestSwitchBetweenTwoHeroesLoadsTheNewHeroState(t *testing.T) {
	knobs := env.Knobs()
	if len(knobs) < 2 {
		t.Skip("no knobs")
	}
	k1, k2 := knobs[0], knobs[1]
	w, dir := switchRig(t)
	state := filepath.Join(dir, "state")
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Holy (the active one) has live files; Zapp's are parked under characters/Zapp (a persisted data dir).
	write(filepath.Join(state, "tuning.json"), `{"version":1,"data":{"overrides":{"`+k1.Key+`":`+ftoa(k1.Max)+`}}}`)
	write(filepath.Join(dir, "goals.json"), "holy")
	write(filepath.Join(dir, "characters", "Zapp", "state", "tuning.json"), `{"version":1,"data":{"overrides":{"`+k2.Key+`":`+ftoa(k2.Max)+`}}}`)
	write(filepath.Join(dir, "characters", "Zapp", "goals.json"), "zapp")
	write(filepath.Join(state, "playcap.json"), `{"usedSec":12,"parked":true}`) // profile level: stays
	before := runtime.NumGoroutine()

	child := func(name string) (*bot.Tuner, env.Tuning) {
		var tune env.Tuning
		tune = env.DefaultTuning()
		tn, err := bot.NewTuner(&tune, bot.Config{}, filepath.Join(state, "tuning.json"))
		if err != nil {
			t.Fatalf("%s: tuner: %v", name, err)
		}
		cat, err := automation.Shipped()
		if err != nil {
			t.Fatal(err)
		}
		g := automation.NewGate(cat, &automation.Ledger{Path: filepath.Join(filepath.Dir(dir), "account-feats.jsonl")},
			func() string { return name }, filepath.Join(state, "automation.json"), nil)
		_ = g.Statuses()
		_ = g.Knobs()
		c := playcap.New(30, time.Now, filepath.Join(state, "playcap.json"))
		_ = c.View()
		return tn, tune
	}
	child("Holy")
	for _, step := range []struct{ from, to string }{{"Holy", "Zapp"}, {"Zapp", "Holy"}, {"Holy", "Zapp"}} {
		writeIntentFor(t, dir, charsel.Intent{From: step.from, To: step.to, ClassIndex: -1})
		if !w.apply() {
			t.Fatalf("%s -> %s: apply refused", step.from, step.to)
		}
		tn, _ := child(step.to)
		want, other := k1, k2
		if step.to == "Zapp" {
			want, other = k2, k1
		}
		if v, _, err := tn.Value(want.Key); err != nil || v != want.Max {
			t.Errorf("%s: %s = %v (%v), want its saved %v", step.to, want.Key, v, err, want.Max)
		}
		if _, src, _ := tn.Value(other.Key); strings.Contains(src, "saved") {
			t.Errorf("%s sees the other hero's saved knob %s (%s)", step.to, other.Key, src)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "goals.json")); string(b) != "zapp" {
		t.Errorf("goals %q", b)
	}
	if _, err := os.Stat(filepath.Join(state, "playcap.json")); err != nil {
		t.Error("the shared play-cap file moved with the hero")
	}
	time.Sleep(50 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Errorf("goroutines %d -> %d", before, after)
	}
}

func ftoa(f float64) string {
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(f, 'f', 4, 64), "0"), ".")
}
