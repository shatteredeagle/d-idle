package points

import (
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/data"
	"d2lod-bot/internal/leveler"
)

func shippedTables(t *testing.T) map[string]*leveler.Build {
	t.Helper()
	files, err := filepath.Glob("../plandata/build-*.json")
	if err != nil || len(files) < 10 {
		t.Fatalf("plan tables not found: %v %d", err, len(files))
	}
	out := map[string]*leveler.Build{}
	for _, f := range files {
		if filepath.Base(f) == "build-catalog.json" {
			continue // the build text catalogue, not a plan table
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		tb, err := leveler.ParseBuild(b)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out[filepath.Base(f)] = tb
	}
	return out
}

// TestHammerdinTableKeepsThePerLevelCap: the hammerdin table used to bank its hammer points and spend 11 of them at clvl
// 18, which game.exe refuses (decomp71 V; capdata moved the overspend to the first legal levels). It once spent 11 at clvl 18, where a skill that needs level 18 takes one (kolbot AutoSkill rule). The
// required level 18 is V (the table's own tags: "reqlevel 18, V skills.txt"). d2d does not enforce the rule (V: fork
// components/rules/rules.hpp can_learn), so the table stays as it is; the real-data sweep of every table is
// TestPerLevelCapOnShippedTablesReal. The rule is no longer a knob (retired); only the table checker keeps it.
func TestHammerdinTableKeepsThePerLevelCap(t *testing.T) {
	tb := shippedTables(t)["build-paladin_hammerdin_endgame90.json"]
	var rows []TableRow
	for _, r := range tb.Rows {
		tr := TableRow{Clvl: r.Clvl, Skills: map[string]int{}}
		for _, s := range r.Skills {
			tr.Skills[s.Skill] += s.Points
		}
		rows = append(rows, tr)
	}
	v := TableViolations(rows, func(s string) (int, bool) { return 18, s == "Blessed Hammer" })
	if len(v) != 0 {
		t.Errorf("%v", v)
	}
}

// TestPerLevelCapOnShippedTablesReal sweeps every shipped table against the real skills.txt (skipped without the install
// tables at /tmp/d2mpq, run on the worker host) and logs each first break; it fails only when a skill has no required level.
func TestPerLevelCapOnShippedTablesReal(t *testing.T) {
	if _, err := os.Stat("/tmp/d2mpq/d2data.mpq"); err != nil {
		t.Skip("no real install at /tmp/d2mpq (run on the worker host)")
	}
	db, err := data.Open("/tmp/d2mpq", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	breaks := 0
	for file, tb := range shippedTables(t) {
		var rows []TableRow
		for _, r := range tb.Rows {
			tr := TableRow{Clvl: r.Clvl, Skills: map[string]int{}}
			for _, s := range r.Skills {
				tr.Skills[s.Skill] += s.Points
			}
			rows = append(rows, tr)
		}
		for _, line := range TableViolations(rows, func(n string) (int, bool) {
			if s := db.SkillByName(n); s != nil {
				return s.ReqLevel, true
			}
			t.Errorf("%s: unknown skill %q", file, n)
			return 0, false
		}) {
			breaks++
			t.Logf("%s: %s", file, line)
		}
	}
	t.Logf("%d first breaks of the per-level cap over the shipped tables", breaks)
}
