package reach

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

func setup(t *testing.T) (*Tables, []Requirement, map[string]string) {
	t.Helper()
	tb, err := LoadTables()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := admit.Load()
	if err != nil {
		t.Fatal(err)
	}
	a2, err := plandata.LoadAct2Plan()
	if err != nil {
		t.Fatal(err)
	}
	return tb, Requirements(rows, a2), Archetypes(a2)
}

func parse(t *testing.T, js string) *leveler.Build {
	t.Helper()
	b, err := leveler.ParseBuild([]byte(js))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Every table of main against every declared life floor: a flag that is not in known_flags.txt fails, and so does a
// listed flag that no longer fires (the file only shrinks). The flags are floors that class base plus stat rows cannot
// reach without gear; the admission rows are themselves U, so they are reported, not hidden.
func TestMainTablesReachDeclaredFloors(t *testing.T) {
	known := map[string]bool{}
	f, err := os.Open("known_flags.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
			known[l] = true
		}
	}
	rs, err := CheckAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) == 0 {
		t.Fatal("no table was checked")
	}
	seen := map[string]bool{}
	for _, r := range rs {
		if r.Status != Fail {
			continue
		}
		seen[r.Key()] = true
		if !known[r.Key()] {
			t.Errorf("new unreachable floor: %s", r.Line())
		}
	}
	for k := range known {
		if !seen[k] {
			t.Errorf("known_flags.txt lists %q but it no longer fails: delete the line", k)
		}
	}
	// the card's own table (our vitality-first variant, card sorcfaith) is clean, every road
	for _, r := range rs {
		if r.Table == "sorceress_leveling_vitfirst" && r.Status != OK {
			t.Errorf("%s", r.Line())
		}
	}
}

// The table as it was before card sorcvit fixed the stat order (testdata) held 51 max life at clvl 12. Card upfloor dropped the
// underground_passage caster life floor (100), so this table no longer fails that road; the 55 life figure (the sorc-b probe's
// own measurement, V) stays pinned so the curve is still checked, and no caster life requirement may name the road.
func TestPreFixSorceressTableNoLongerFailsRoad(t *testing.T) {
	tb, reqs, arch := setup(t)
	js, err := os.ReadFile("testdata/violation_sololeveling_sorceress_leveling_prefix.json")
	if err != nil {
		t.Fatal(err)
	}
	b := parse(t, string(js))
	curve, err := tb.Curve(b, 12)
	if err != nil {
		t.Fatal(err)
	}
	if got := curve[11].Life; got != 55 {
		t.Errorf("pre-fix life at clvl 12 = %d, want 55 (the probe: 51 at clvl 12, 55 after row 12's two vitality points)", got)
	}
	rs, err := tb.Check(b, reqs, arch)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		if strings.Contains(r.Req.Source, "underground_passage (caster)") {
			t.Errorf("caster underground_passage requirement still present: %s", r.Line())
		}
	}
}

// Two classes: the Sorceress (caster, life 2 per vitality point) and the Paladin (melee, 3 per point), all points in
// vitality, so the numbers are plain arithmetic: Sorceress 40 + 7 + 35*2 = 117 at clvl 8 (the sorcvit card's figure),
// Paladin 55 + 14 + 35*3 = 174.
func TestCurveTwoClasses(t *testing.T) {
	tb, _, _ := setup(t)
	rows := `"rows":[{"clvl":2,"vitality":5},{"clvl":3,"vitality":5},{"clvl":4,"vitality":5},{"clvl":5,"vitality":5},{"clvl":6,"vitality":5},{"clvl":7,"vitality":5},{"clvl":8,"vitality":5}]`
	for _, c := range []struct {
		class string
		want  int
	}{{"sorceress", 117}, {"paladin", 174}} {
		b := parse(t, `{"build":"x","class":"`+c.class+`",`+rows+`}`)
		cv, err := tb.Curve(b, 8)
		if err != nil {
			t.Fatal(err)
		}
		if got := cv[7].Life; got != c.want {
			t.Errorf("%s life at clvl 8 = %d, want %d", c.class, got, c.want)
		}
	}
}

// A row that spends more than the hero has earned is HELD, not spent early and not dropped.
func TestCurveHoldsUnearnedPoints(t *testing.T) {
	tb, _, _ := setup(t)
	b := parse(t, `{"build":"x","class":"sorceress","rows":[{"clvl":2,"vitality":10}]}`)
	cv, err := tb.Curve(b, 4)
	if err != nil {
		t.Fatal(err)
	}
	if cv[1].Vit != 10+5 || cv[1].Held != 0 {
		t.Errorf("clvl 2: vit %d held %d, want 15 and 0", cv[1].Vit, cv[1].Held)
	}
	if cv[2].Vit != 10+10 || cv[3].Vit != 10+10 || cv[3].Held != 5 {
		t.Errorf("held points wrong: clvl 3 vit %d, clvl 4 vit %d held %d", cv[2].Vit, cv[3].Vit, cv[3].Held)
	}
}

// A floor the table's rows cannot decide (the rows ended before the plan wants it) is UNKNOWN, never a pass.
func TestUnknownWhenTableEnded(t *testing.T) {
	tb, _, arch := setup(t)
	b := parse(t, `{"build":"short","class":"sorceress","rows":[{"clvl":2,"energy":5}]}`)
	rs, err := tb.Check(b, []Requirement{{Source: "x", Archetype: "caster", WantClvl: 20, MinLife: 500}}, arch)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 1 || rs[0].Status != Unknown {
		t.Fatalf("got %+v, want one UNKNOWN", rs)
	}
}

// An unknown class is an error naming it, never another class's row.
func TestUnknownClassIsAnError(t *testing.T) {
	tb, _, arch := setup(t)
	b := &leveler.Build{Name: "odd", Class: "wizard"}
	if _, err := tb.Curve(b, 5); err == nil || !strings.Contains(err.Error(), "wizard") {
		t.Errorf("Curve error %v does not name the class", err)
	}
	if _, err := tb.Check(b, nil, arch); err == nil || !strings.Contains(err.Error(), "wizard") {
		t.Errorf("Check error %v does not name the class", err)
	}
}

// The generator on two classes of a synthetic extract (a caster and a melee class, mirroring charstats.txt columns).
func TestFromCharstatsTSV(t *testing.T) {
	tsv := "class\tstr\tdex\tint\tvit\tLifePerLevel\tManaPerLevel\tLifePerVitality\tManaPerMagic\tStatPerLevel\n" +
		"Sorceress\t10\t25\t35\t10\t4\t8\t8\t8\t5\nExpansion\t\t\t\t\t\t\t\t\t\nBarbarian\t30\t20\t10\t25\t8\t4\t16\t4\t5\n"
	got, err := FromCharstatsTSV(strings.NewReader(tsv), map[string][2]int{"sorceress": {40, 35}, "barbarian": {55, 10}})
	if err != nil {
		t.Fatal(err)
	}
	if c := got.Classes["barbarian"]; c.LifePerVit != 16 || c.StartLife != 55 || got.BaseStats["barbarian"] != [4]int{30, 20, 25, 10} {
		t.Fatalf("barbarian row %+v %v", c, got.BaseStats["barbarian"])
	}
	if c := got.Classes["sorceress"]; c.LifePerLevel != 4 || c.ManaPerEnergy != 8 || got.BaseStats["sorceress"] != [4]int{10, 25, 10, 35} {
		t.Fatalf("sorceress row %+v", c)
	}
	if _, err := FromCharstatsTSV(strings.NewReader(tsv), map[string][2]int{"sorceress": {40, 35}}); err == nil {
		t.Fatal("a class without start pools must be an error")
	}
}

// The committed table equals the real extract when this box has it (V source); otherwise skipped.
func TestCharstatsMatchExtract(t *testing.T) {
	path := os.Getenv("D2_CHARSTATS_TSV")
	if path == "" {
		home, _ := os.UserHomeDir()
		path = home + "/.cache/d2lod-cheat-data/charstats.tsv"
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("no extracted charstats.tsv at " + path)
	}
	want, err := GenerateCharstats(path)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile("charstats.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != string(have) {
		t.Fatal("charstats.json differs from the extract: go run ./cmd/reachcheck -gen-charstats " + path + " > internal/reach/charstats.json")
	}
}
