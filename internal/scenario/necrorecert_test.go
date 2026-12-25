package scenario

import (
	"reflect"
	"slices"
	"testing"

	"d2lod-bot/internal/plandata"
)

// Card necrorecert (TASK-75218): the two Necromancer recert rows differ only in the build, carry the registered seeds
// and the same knobs as the b/c arms they copy.
func TestNecrorecertRows(t *testing.T) {
	f, err := LoadFile("../../tools/provingground/scenarios/levelfresh.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		build string
		seeds []int64
	}{
		"level.fresh-andariel-necro-b-recert": {"sololeveling_necromancer_start", []int64{6400, 6401, 6402}},
		"level.fresh-andariel-necro-c-recert": {"necromancer_summoner_normal30", []int64{6403, 6404, 6405}},
	}
	byID := map[string]Scenario{}
	for _, s := range f.Scenarios {
		byID[s.ID] = s
	}
	for id, w := range want {
		s, ok := byID[id]
		if !ok {
			t.Fatalf("row %s missing", id)
		}
		if s.Trigger.Build != w.build {
			t.Errorf("%s build = %q, want %q", id, s.Trigger.Build, w.build)
		}
		if !reflect.DeepEqual(s.Matrix.Seeds, w.seeds) {
			t.Errorf("%s seeds = %v, want %v", id, s.Matrix.Seeds, w.seeds)
		}
		if s.ExpectLabel != "Earned" || s.Budget.StopOn != "boss_killed" {
			t.Errorf("%s label %q stop_on %q", id, s.ExpectLabel, s.Budget.StopOn)
		}
		if !slices.Contains(plandata.TableIDs(plandata.FS), s.Trigger.Build) {
			t.Errorf("%s: build %q is not a plan table", id, s.Trigger.Build)
		}
		base := byID[id[:len(id)-len("-recert")]]
		if !reflect.DeepEqual(s.Trigger.Knobs, base.Trigger.Knobs) {
			t.Errorf("%s knobs differ from %s", id, base.ID)
		}
	}
}
