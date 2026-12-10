package main

import (
	"d2lod-bot/internal/automation"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Card soaktrip: the accelerated lab row app.preset-fresh-andariel must run exactly the knobs the app lays under the
// player preset (dIdleTuning), so the row cannot drift from what ships. After changing dIdleTuning, copy the map into
// trigger.knobs of tools/provingground/scenarios/apppreset.json.
func TestAppPresetRowKnobsEqualDIdleTuning(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "tools", "provingground", "scenarios", "apppreset.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Scenarios []struct {
			ID      string `json:"id"`
			Trigger struct {
				Knobs  map[string]float64 `json:"knobs"`
				Driver string             `json:"driver"`
				Build  string             `json:"build"`
			} `json:"trigger"`
		} `json:"scenarios"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Scenarios) != 1 || f.Scenarios[0].ID != "app.preset-fresh-andariel" {
		t.Fatalf("want the one row app.preset-fresh-andariel, got %+v", f.Scenarios)
	}
	tr := f.Scenarios[0].Trigger
	if tr.Driver != "" || tr.Build != "" {
		t.Fatalf("the app preset row taps nothing and uses the class default plan, got driver %q build %q", tr.Driver, tr.Build)
	}
	// The row is the player stand-in: the app's knobs plus every earned automation unlocked (ADR 0036 item 7).
	want := map[string]float64{}
	for k, v := range dIdleTuning {
		want[k] = v
	}
	cat, err := automation.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range cat.AllKnobs() {
		want[k] = v
	}
	for k, v := range want {
		if got, ok := tr.Knobs[k]; !ok || got != v {
			t.Errorf("row knob %s = %v (present %v), the app preset plus unlocks has %v", k, got, ok, v)
		}
	}
	for k := range tr.Knobs {
		if _, ok := want[k]; !ok {
			t.Errorf("row knob %s is not in dIdleTuning or an unlock", k)
		}
	}
}
