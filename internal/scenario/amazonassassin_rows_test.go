package scenario_test

import (
	"os"
	"reflect"
	"testing"

	"d2lod-bot/internal/scenario"
)

// The earned Andariel rows of the Amazon and the Assassin (card amazonassassinrows) are clones of level.fresh-andariel-necro-b:
// same knobs, driver, taps, budget and asserts; only class, build table and seeds differ. Two classes, one shape.
func TestAmazonAssassinAndarielRows(t *testing.T) {
	all, err := scenario.LoadDir("../../tools/provingground/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]scenario.Scenario{}
	for _, s := range all {
		byID[s.ID] = s
	}
	ref, ok := byID["level.fresh-andariel-necro-b"]
	if !ok {
		t.Fatal("reference row level.fresh-andariel-necro-b is missing")
	}
	reg, err := os.ReadFile("../../data/seeds/heldout.d/amazonassassin.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ id, class, build string }{
		{"level.fresh-andariel-amazon-b", "Amazon", "sololeveling_amazon_start"},
		{"level.fresh-andariel-assassin-b", "Assassin", "sololeveling_assassin_start"},
	} {
		s, ok := byID[c.id]
		if !ok {
			t.Fatalf("%s is missing", c.id)
		}
		if s.ExpectLabel != "Earned" || !reflect.DeepEqual(s.Matrix.Classes, []string{c.class}) || s.Trigger.Build != c.build {
			t.Errorf("%s: label %q classes %v build %q", c.id, s.ExpectLabel, s.Matrix.Classes, s.Trigger.Build)
		}
		if _, err := os.Stat("../../internal/plandata/build-" + c.build + ".json"); err != nil {
			t.Errorf("%s: build table: %v", c.id, err)
		}
		if len(s.Matrix.Seeds) != 4 {
			t.Errorf("%s: %d seeds, want 4", c.id, len(s.Matrix.Seeds))
		}
		for _, seed := range s.Matrix.Seeds {
			if !scenario.SeedRegistered(reg, seed) {
				t.Errorf("%s: seed %d is not registered in heldout.d/amazonassassin.json", c.id, seed)
			}
		}
		if !reflect.DeepEqual(s.Trigger.Knobs, ref.Trigger.Knobs) || s.Trigger.Driver != ref.Trigger.Driver || s.Trigger.Goals != ref.Trigger.Goals {
			t.Errorf("%s: knobs, driver or goals differ from the reference row", c.id)
		}
		if s.Budget.StopOn != "boss_killed" || s.Budget != ref.Budget {
			t.Errorf("%s: budget %+v, want the reference %+v", c.id, s.Budget, ref.Budget)
		}
		if !reflect.DeepEqual(s.Pre, ref.Pre) {
			t.Errorf("%s: pre %+v differs from the reference (no setup writes)", c.id, s.Pre)
		}
		kinds := map[string]bool{}
		for _, a := range s.Assert {
			kinds[a.Kind] = true
		}
		if !kinds["no_writes"] || !kinds["boss_killed"] {
			t.Errorf("%s: asserts %v, want no_writes and boss_killed", c.id, kinds)
		}
	}
}
