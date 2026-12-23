package scenario

import (
	"reflect"
	"slices"
	"testing"

	"d2lod-bot/internal/plandata"
)

// Card slmerc-arm (TASK-75317): per class a control and an arm that differ only in merc.enabled, on the same registered
// seeds, with the control keeping the recert rows' knobs.
func TestSlmercRows(t *testing.T) {
	f, err := LoadFile("../../tools/provingground/scenarios/slmerc.json")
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
	if len(byID) != 4 {
		t.Fatalf("want 4 rows, got %d", len(byID))
	}
	for _, c := range []struct {
		pre, class, recert string
	}{
		{"pal", "Paladin", "level.fresh-andariel-b-recert"},
		{"sorc", "Sorceress", "level.fresh-andariel-sorc-b-recert"},
	} {
		ctl, arm := byID["level.slmerc-"+c.pre+"-control"], byID["level.slmerc-"+c.pre+"-nohire"]
		var base Scenario
		for _, s := range rec.Scenarios {
			if s.ID == c.recert {
				base = s
			}
		}
		if !reflect.DeepEqual(ctl.Trigger.Knobs, base.Trigger.Knobs) {
			t.Errorf("%s control knobs %v differ from %s", c.class, ctl.Trigger.Knobs, c.recert)
		}
		want := map[string]any{"merc.enabled": float64(0)}
		for k, v := range base.Trigger.Knobs {
			want[k] = v
		}
		if !reflect.DeepEqual(arm.Trigger.Knobs, want) {
			t.Errorf("%s arm knobs = %v, want the control's plus merc.enabled 0", c.class, arm.Trigger.Knobs)
		}
		if len(ctl.Matrix.Seeds) != 12 || !reflect.DeepEqual(ctl.Matrix.Seeds, arm.Matrix.Seeds) {
			t.Errorf("%s seeds must be 12 and equal in both arms: %v / %v", c.class, ctl.Matrix.Seeds, arm.Matrix.Seeds)
		}
		if !reflect.DeepEqual(ctl.Matrix.Classes, []string{c.class}) || ctl.Trigger.Build != base.Trigger.Build || arm.Trigger.Build != base.Trigger.Build {
			t.Errorf("%s class or build differs", c.class)
		}
		if arm.Budget.StopOn != "boss_killed" || !slices.Contains(plandata.TableIDs(plandata.FS), arm.Trigger.Build) {
			t.Errorf("%s budget or build wrong", c.class)
		}
	}
}
