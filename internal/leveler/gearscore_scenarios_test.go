package leveler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/gearscore"
)

// A scenario row with leveler.gearScore on must run a build table the gear weights list: the leveler errors for any
// other table (no class-default fallback), which would break every gear decision of the arm. A row that names no build
// runs the class default or fresh table (SelectBuild).
func TestScenarioGearScoreBuildsListed(t *testing.T) {
	w, err := gearscore.Default()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("../../tools/provingground/scenarios/*.json")
	if len(files) == 0 {
		t.Skip("no scenario files")
	}
	check := func(where, selector, class string) {
		name := ResolveBuild(selector, class)
		b, err := LoadBuild(name, "")
		if err != nil {
			t.Errorf("%s: build %q: %v", where, name, err)
			return
		}
		if _, ok := w.Builds[b.Name]; !ok {
			t.Errorf("%s: build table %q has no row in internal/gearscore/weights.json", where, b.Name)
		}
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Scenarios []struct {
				ID      string `json:"id"`
				Matrix  struct{ Classes []string }
				Trigger struct {
					Build string
					Knobs map[string]any
				}
			}
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		for _, s := range doc.Scenarios {
			if v, _ := s.Trigger.Knobs["leveler.gearScore"].(float64); v != 1 {
				continue
			}
			where := filepath.Base(f) + " " + s.ID
			for _, c := range s.Matrix.Classes {
				class := strings.ToLower(c)
				if s.Trigger.Build != "" {
					check(where, s.Trigger.Build, class)
					continue
				}
				check(where+" (class default)", DefaultBuildName(class), class)
				if v2 := freshBuild[class]; v2 != "" {
					check(where+" (fresh table)", v2, class)
				}
			}
		}
	}
}

// Every table the leveler can load has a weights row, so no build the bot can select errors once gearScore is on.
func TestEveryTableHasGearWeights(t *testing.T) {
	w, err := gearscore.Default()
	if err != nil {
		t.Fatal(err)
	}
	for sel := range buildFiles {
		b, err := LoadBuild(sel, "")
		if err != nil {
			t.Errorf("%s: %v", sel, err)
			continue
		}
		if _, ok := w.Builds[b.Name]; !ok {
			t.Errorf("table %q (selector %q) has no row in internal/gearscore/weights.json", b.Name, sel)
		}
	}
}
