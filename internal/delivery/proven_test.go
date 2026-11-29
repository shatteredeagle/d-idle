package delivery

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	capdata "d2lod-bot/data/capabilities"
)

type provenFile struct {
	Rows []struct {
		Skill    string   `json:"skill"`
		Scenario string   `json:"scenario"`
		Runs     []string `json:"runs"`
		Writes   *int     `json:"writes_after_start"`
		Date     string   `json:"date"`
		Evidence string   `json:"evidence"`
	} `json:"rows"`
}

func scenarioIDs(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("../../tools/provingground/scenarios/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scenario files: %v", err)
	}
	ids := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var s struct {
			Scenarios []struct {
				ID string `json:"id"`
			} `json:"scenarios"`
		}
		if json.Unmarshal(b, &s) != nil {
			continue
		}
		for _, sc := range s.Scenarios {
			ids[sc.ID] = true
		}
	}
	return ids
}

// Every promotion row names a real scenario, zero-write runs of it and a date. The Paladin promotion of
// 2026-11-29 lifts exactly four castable class skills (Attack is a generic) and leaves the unproven ones alone.
func TestProvenRowsAreEvidenced(t *testing.T) {
	var p provenFile
	if err := json.Unmarshal(capdata.Proven, &p); err != nil {
		t.Fatal(err)
	}
	ids := scenarioIDs(t)
	for _, r := range p.Rows {
		if !ids[r.Scenario] {
			t.Errorf("%s: scenario %q does not exist in tools/provingground/scenarios", r.Skill, r.Scenario)
		}
		if r.Writes == nil || *r.Writes != 0 {
			t.Errorf("%s: writes_after_start must be present and 0", r.Skill)
		}
		if len(r.Runs) == 0 || r.Date == "" || r.Evidence == "" {
			t.Errorf("%s: a row needs runs, date and evidence", r.Skill)
		}
		for _, run := range r.Runs {
			if !strings.HasPrefix(run, r.Scenario+"_") {
				t.Errorf("%s: run %q is not a run of %s", r.Skill, run, r.Scenario)
			}
		}
	}
	tb := load(t)
	proven, err := ProvenSkills(capdata.Proven, "d2d")
	if err != nil {
		t.Fatal(err)
	}
	before, after := tb.Tiers(map[string]bool{}), tb.Tiers(proven)
	var lifted []string
	for n, tier := range after {
		if tier == Supported && before[n] != Supported {
			lifted = append(lifted, n)
		}
	}
	sort.Strings(lifted)
	// Paladin 2026-11-29 (four) plus the Sorceress example (cold profile) of the same day: the projectile, nova and
	// upkeep/state tuples (docs/probes/sorceress-proof-2026-11-29.md section 6).
	if want := "Charged Bolt,Frost Nova,Frozen Armor,Holy Fire,Ice Blast,Ice Bolt,Might,Prayer,Zeal"; strings.Join(lifted, ",") != want {
		t.Errorf("skills lifted to supported = %v, want %s", lifted, want)
	}
	if !proven["Attack"] {
		t.Error("Attack (generic) must have its row")
	}
	for _, n := range []string{"Blessed Hammer", "Concentration", "Thorns", "Holy Shield",
		"Glacial Spike", "Energy Shield", "Static Field", "Blizzard"} {
		if after[n] != Experimental {
			t.Errorf("%s must stay experimental, got %s", n, after[n])
		}
	}
	for _, n := range []string{"Charge", "Lightning", "Chain Lightning"} {
		if after[n] != Unsupported {
			t.Errorf("%s must stay unsupported, got %s", n, after[n])
		}
	}
}
