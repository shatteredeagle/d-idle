package scenario

import (
	"reflect"
	"slices"
	"testing"

	"d2lod-bot/internal/plandata"
)

// Card palrepl (TASK-75299): the replication row sets exactly the two SoloLeveling knobs and the registered seeds, on a
// build that exists. Any extra knob would make it a different experiment.
func TestPalreplRow(t *testing.T) {
	f, err := LoadFile("../../tools/provingground/scenarios/palrepl.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Scenarios) != 1 || f.Scenarios[0].ID != "level.fresh-andariel-b-palrepl" {
		t.Fatalf("want the one row level.fresh-andariel-b-palrepl, got %+v", f.Scenarios)
	}
	s := f.Scenarios[0]
	want := map[string]any{"leveler.gearScore": float64(1), "quests.andarielGateLevel": float64(0)}
	if !reflect.DeepEqual(s.Trigger.Knobs, want) {
		t.Errorf("knobs = %v, want exactly %v", s.Trigger.Knobs, want)
	}
	if !reflect.DeepEqual(s.Matrix.Seeds, []int64{6393, 6394, 6395, 6396, 6397}) {
		t.Errorf("seeds = %v", s.Matrix.Seeds)
	}
	if s.Budget.StopOn != "boss_killed" {
		t.Errorf("stop_on = %q", s.Budget.StopOn)
	}
	if !slices.Contains(plandata.TableIDs(plandata.FS), s.Trigger.Build) {
		t.Errorf("build %q is not a plan table of internal/plandata", s.Trigger.Build)
	}
}
