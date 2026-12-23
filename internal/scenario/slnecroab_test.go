package scenario

import (
	"reflect"
	"slices"
	"testing"

	"d2lod-bot/internal/plandata"
)

// Card necro-ab (TASK-75314): the two Necromancer arms differ only in trigger.build, share 12 seeds and keep the
// knobs of the earned necro rows.
func TestSlnecroabRows(t *testing.T) {
	f, err := LoadFile("../../tools/provingground/scenarios/slnecroab.json")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := LoadFile("../../tools/provingground/scenarios/levelfresh.json")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Scenario{}
	for _, s := range f.Scenarios {
		byID[s.ID] = s
	}
	if len(byID) != 2 {
		t.Fatalf("want 2 rows, got %d", len(byID))
	}
	for _, c := range []struct{ id, src, build string }{
		{"level.necroab-summoner", "level.fresh-andariel-necro-c", "necromancer_summoner_normal30"},
		{"level.necroab-slstart", "level.fresh-andariel-necro-b", "sololeveling_necromancer_start"},
	} {
		s := byID[c.id]
		var base Scenario
		for _, b := range rec.Scenarios {
			if b.ID == c.src {
				base = b
			}
		}
		if !reflect.DeepEqual(s.Trigger.Knobs, base.Trigger.Knobs) || s.Trigger.Build != c.build || base.Trigger.Build != c.build {
			t.Errorf("%s knobs or build differ from %s", c.id, c.src)
		}
		if len(s.Matrix.Seeds) != 12 || !reflect.DeepEqual(s.Matrix.Seeds, byID["level.necroab-summoner"].Matrix.Seeds) {
			t.Errorf("%s seeds must be 12 and equal in both arms: %v", c.id, s.Matrix.Seeds)
		}
		for _, sd := range s.Matrix.Seeds {
			if slices.Contains(base.Matrix.Seeds, sd) {
				t.Errorf("%s reuses seed %d of %s", c.id, sd, c.src)
			}
		}
		if !reflect.DeepEqual(s.Matrix.Classes, []string{"Necromancer"}) || s.Budget.StopOn != "boss_killed" || !slices.Contains(plandata.TableIDs(plandata.FS), s.Trigger.Build) {
			t.Errorf("%s class, budget or build wrong", c.id)
		}
	}
}
