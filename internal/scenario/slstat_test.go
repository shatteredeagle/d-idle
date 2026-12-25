package scenario

import (
	"reflect"
	"slices"
	"testing"

	"d2lod-bot/internal/plandata"
)

// Card slstat-arms (TASK-75316): per class a control on our default table and an arm on the SoloLeveling start table that
// differ only in trigger.build, on the same registered seeds, with the control keeping the recert rows' knobs.
func TestSlstatRows(t *testing.T) {
	f, err := LoadFile("../../tools/provingground/scenarios/slstat.json")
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
		pre, class, recert, ctlBuild, armBuild string
	}{
		{"pal", "Paladin", "level.fresh-andariel-b-recert", "paladin-normal30", "sololeveling_paladin_start"},
		{"sorc", "Sorceress", "level.fresh-andariel-sorc-b-recert", "sorceress_normal30", "sololeveling_sorceress_leveling"},
	} {
		ctl, arm := byID["level.slstat-"+c.pre+"-control"], byID["level.slstat-"+c.pre+"-sl"]
		var base Scenario
		for _, s := range rec.Scenarios {
			if s.ID == c.recert {
				base = s
			}
		}
		if !reflect.DeepEqual(ctl.Trigger.Knobs, base.Trigger.Knobs) || !reflect.DeepEqual(arm.Trigger.Knobs, base.Trigger.Knobs) {
			t.Errorf("%s knobs differ from %s", c.class, c.recert)
		}
		if ctl.Trigger.Build != c.ctlBuild || arm.Trigger.Build != c.armBuild {
			t.Errorf("%s builds = %q / %q", c.class, ctl.Trigger.Build, arm.Trigger.Build)
		}
		ids := plandata.TableIDs(plandata.FS)
		if !slices.Contains(ids, c.ctlBuild) || !slices.Contains(ids, c.armBuild) {
			t.Errorf("%s: a build is not a plan table", c.class)
		}
		if len(ctl.Matrix.Seeds) != 12 || !reflect.DeepEqual(ctl.Matrix.Seeds, arm.Matrix.Seeds) {
			t.Errorf("%s seeds must be 12 and equal in both arms: %v / %v", c.class, ctl.Matrix.Seeds, arm.Matrix.Seeds)
		}
		if !reflect.DeepEqual(ctl.Matrix.Classes, []string{c.class}) || !reflect.DeepEqual(arm.Matrix.Classes, ctl.Matrix.Classes) {
			t.Errorf("%s class differs", c.class)
		}
		if !reflect.DeepEqual(ctl.Trigger, withBuild(arm.Trigger, c.ctlBuild)) || !reflect.DeepEqual(ctl.Budget, arm.Budget) || !reflect.DeepEqual(ctl.Pre, arm.Pre) {
			t.Errorf("%s rows differ in more than the build", c.class)
		}
		if arm.Budget.StopOn != "boss_killed" {
			t.Errorf("%s budget wrong", c.class)
		}
	}
}

func withBuild(t Trigger, b string) Trigger { t.Build = b; return t }
