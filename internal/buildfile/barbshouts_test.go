package buildfile_test

import (
	"testing"

	"d2lod-bot/internal/agency"
	"d2lod-bot/internal/buildfile"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

// barbshouts: the default Barbarian table (new Howl, Shout, Double Throw, Battle Orders, Frenzy rows) and the default
// Druid table (a second class, unchanged) are legal row by row: cap, required level, prerequisite (V skills.txt rules).
func TestDefaultTablesLegal(t *testing.T) {
	c, err := agency.LoadCaps()
	if err != nil {
		t.Fatal(err)
	}
	rules := c.BuildRules()
	for _, name := range []string{"barbarian_melee_normal30", "druid_fire_normal30"} {
		raw, err := plandata.FS.ReadFile("build-" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		lb, err := leveler.ParseBuild(raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range buildfile.CheckTable(lb, rules) {
			t.Errorf("%s: %s", name, p)
		}
	}
}
