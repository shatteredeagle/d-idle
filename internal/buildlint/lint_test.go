package buildlint

import (
	"errors"
	"strings"
	"testing"
)

func fixtureTables() Tables {
	return Tables{
		Skills: map[string]Skill{
			"Charged Bolt": {Class: "sorceress", ReqLevel: 1},
			"Static Field": {Class: "sorceress", ReqLevel: 6, ReqSkills: []string{"Charged Bolt"}},
			"Might":        {Class: "paladin", ReqLevel: 1},
			"Zeal":         {Class: "paladin", ReqLevel: 12, ReqSkills: []string{"Might"}},
		},
		Generic: map[string]bool{"Attack": true},
		Quests:  map[string]Quest{"radament": {SkillPoints: 1}, "lam_esen": {StatPoints: 5}},
		Classes: []string{"sorceress", "paladin"},
	}
}

// rows builds a plan table: one 1-point row per skill name, clvl 2.. in order, 5 Vitality each.
func rows(first int, skills ...string) []Row {
	var out []Row
	for i, s := range skills {
		out = append(out, Row{Clvl: first + i, Vit: 5, Skills: []Spend{{Skill: s, Points: 1}}})
	}
	return out
}

func has(vs []Violation, rule, key string) bool {
	for _, v := range vs {
		if v.Rule == rule && v.Key == key {
			return true
		}
	}
	return false
}

func TestGoodBuildsPass(t *testing.T) {
	ts := fixtureTables()
	for _, b := range []Build{
		{Name: "sorc", Class: "sorceress", Rows: rows(2, "Charged Bolt", "Charged Bolt", "Charged Bolt", "Charged Bolt", "Charged Bolt", "Static Field"), Refs: []string{"Attack", "Static Field"}},
		{Name: "pal", Class: "paladin", Rows: rows(2, "Might", "Might", "Might", "Might", "Might", "Might", "Might", "Might", "Might", "Might", "Zeal")},
	} {
		if vs := LintBuild(ts, b); len(vs) != 0 {
			t.Errorf("%s: %v", b.Name, vs)
		}
	}
}

func TestEachRuleFires(t *testing.T) {
	ts := fixtureTables()
	cases := []struct {
		name  string
		b     Build
		rule  string
		key   string
		level int
	}{
		{"sorc points", Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 2, Skills: []Spend{{Skill: "Charged Bolt", Points: 2}}}}}, RulePoints, "level-points", 2},
		{"pal points", Build{Name: "a", Class: "paladin", Rows: []Row{{Clvl: 3, Skills: []Spend{{Skill: "Might", Points: 3}}}}}, RulePoints, "level-points", 3},
		{"quest twice", Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 5, Skills: []Spend{{"Charged Bolt", 2, "radament"}}}}}, RulePoints, "quest:radament", 5},
		{"quest unknown", Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 5, Skills: []Spend{{"Charged Bolt", 1, "nope"}}}}}, RulePoints, "quest:nope", 5},
		{"sorc reqlevel", Build{Name: "a", Class: "sorceress", Rows: rows(2, "Charged Bolt", "Static Field")}, RuleReqLevel, "Static Field", 3},
		{"pal reqlevel", Build{Name: "a", Class: "paladin", Rows: rows(2, "Might", "Zeal")}, RuleReqLevel, "Zeal", 3},
		{"sorc prereq", Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 7, Skills: []Spend{{Skill: "Static Field", Points: 1}}}}}, RulePrereq, "Static Field<-Charged Bolt", 7},
		{"pal prereq", Build{Name: "a", Class: "paladin", Rows: []Row{{Clvl: 15, Skills: []Spend{{Skill: "Zeal", Points: 1}}}}}, RulePrereq, "Zeal<-Might", 15},
		{"unknown skill", Build{Name: "a", Class: "sorceress", Rows: rows(2, "Frobnicate")}, RuleSkill, "Frobnicate/unknown", 2},
		{"wrong class", Build{Name: "a", Class: "sorceress", Rows: rows(2, "Might")}, RuleSkill, "Might/class", 2},
		{"unknown class", Build{Name: "a", Class: "witch"}, RuleSkill, "class:witch", 0},
		{"over max", Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 80, Skills: []Spend{{Skill: "Charged Bolt", Points: 21}}}, {Clvl: 90}}}, RuleSkill, "Charged Bolt/max", 80},
		{"stats", Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 2, Str: 11}}}, RuleStats, "stat-points", 2},
		{"stats pal", Build{Name: "a", Class: "paladin", Rows: []Row{{Clvl: 2, Dex: 6, Ene: 6}}}, RuleStats, "stat-points", 2},
		{"bad ref", Build{Name: "a", Class: "sorceress", Refs: []string{"Might"}}, RuleRefs, "ref:Might", 0},
		{"missing ref", Build{Name: "a", Class: "paladin", Refs: []string{"Nothing"}}, RuleRefs, "ref:Nothing", 0},
	}
	for _, c := range cases {
		vs := LintBuild(ts, c.b)
		if !has(vs, c.rule, c.key) {
			t.Errorf("%s: want %s %s, got %v", c.name, c.rule, c.key, vs)
			continue
		}
		for _, v := range vs {
			if v.Rule == c.rule && v.Key == c.key && v.Level != c.level {
				t.Errorf("%s: level %d, want %d", c.name, v.Level, c.level)
			}
		}
	}
}

func TestStatQuestAllowance(t *testing.T) {
	ts := fixtureTables()
	// Lam Esen adds 5 once the table reaches clvl 20: 5 per level (95) plus 5 is fine at clvl 20, one more is not.
	if vs := LintBuild(ts, Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 20, Str: 100}}}); len(vs) != 0 {
		t.Errorf("100 stat points at clvl 20 with Lam Esen: %v", vs)
	}
	if vs := LintBuild(ts, Build{Name: "a", Class: "sorceress", Rows: []Row{{Clvl: 20, Str: 101}}}); !has(vs, RuleStats, "stat-points") {
		t.Errorf("101 stat points at clvl 20 pass: %v", vs)
	}
}

func TestCatalogRules(t *testing.T) {
	ts := fixtureTables()
	builds := []Build{{Name: "sorc_a", Class: "sorceress", Rows: rows(2, "Charged Bolt")}}
	c := Catalog{
		Default: map[string]string{"sorceress": "b1"},
		Tables:  map[string][]string{"b1": {"sorc_a"}, "b2": {"gone"}},
	}
	vs := LintAll(ts, builds, c)
	if !has(vs, RuleDefault, "default:paladin") {
		t.Errorf("paladin without a default not reported: %v", vs)
	}
	if !has(vs, RuleRefs, "table:gone") {
		t.Errorf("missing plan table not reported: %v", vs)
	}
	if has(vs, RuleDefault, "default:sorceress") {
		t.Errorf("sorceress default reported: %v", vs)
	}
	c.Err = errors.New("catalog: boom")
	if vs := LintAll(ts, builds, c); !has(vs, RuleRefs, "catalogue") {
		t.Errorf("catalogue error not reported: %v", vs)
	}
	builds[0].RespecTo = "nowhere"
	if vs := LintAll(ts, builds, c); !has(vs, RuleRefs, "respec:nowhere") {
		t.Errorf("respec target not reported: %v", vs)
	}
}

func TestAllowlistFilter(t *testing.T) {
	vs := []Violation{{Build: "a", Rule: "B2", Key: "X"}, {Build: "b", Rule: "B1", Key: "level-points"}}
	allow := []Allow{{Build: "a", Rule: "B2", Key: "X", Reason: "r", Card: "c"}, {Build: "z", Rule: "B3", Key: "Y", Reason: "r", Card: "c"}}
	fresh, stale := Filter(vs, allow)
	if len(fresh) != 1 || fresh[0].Build != "b" {
		t.Errorf("fresh = %v", fresh)
	}
	if len(stale) != 1 || stale[0].Build != "z" {
		t.Errorf("stale = %v", stale)
	}
	if _, err := ParseAllow([]byte(`{"entries":[{"build":"a","rule":"B1","key":"k"}]}`)); err == nil || !strings.Contains(err.Error(), "reason") {
		t.Errorf("entry without reason accepted: %v", err)
	}
}

// The embedded plan data: no violation outside allowlist.json, and no stale allowlist entry. Fix the data or add an
// allowlist entry with a reason and a card; never edit this test to pass.
func TestPlanDataHasNoNewViolations(t *testing.T) {
	vs, err := Run()
	if err != nil {
		t.Fatal(err)
	}
	allow, err := LoadAllow()
	if err != nil {
		t.Fatal(err)
	}
	fresh, stale := Filter(vs, allow)
	for _, v := range fresh {
		t.Errorf("%s (%s) clvl %d rule %s: %s", v.Build, v.Class, v.Level, v.Rule, v.Detail)
	}
	for _, a := range stale {
		t.Errorf("allowlist entry %s %s %s no longer occurs: remove it", a.Build, a.Rule, a.Key)
	}
}

// The lint really reads data: a real Sorceress and Paladin table are loaded and a mutated copy of each fails.
func TestRealTablesLoadAndMutate(t *testing.T) {
	ts, err := LoadTables()
	if err != nil {
		t.Fatal(err)
	}
	bs, err := LoadBuilds()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, b := range bs {
		if seen[b.Class] || len(b.Rows) == 0 || (b.Class != "sorceress" && b.Class != "paladin") {
			continue
		}
		seen[b.Class] = true
		b.Rows = append([]Row(nil), b.Rows...)
		b.Rows[0].Str += 40
		b.Rows[0].Skills = []Spend{{Skill: "Not A Skill", Points: 1}}
		vs := LintBuild(ts, b)
		if !has(vs, RuleStats, "stat-points") && !has(vs, RuleSkill, "Not A Skill/unknown") {
			t.Errorf("%s: mutation not caught: %v", b.Name, vs)
		}
	}
	if len(seen) != 2 {
		t.Errorf("classes sampled: %v", seen)
	}
}

func TestCapRuleB8(t *testing.T) {
	ts := fixtureTables()
	// Might (req 1): the nth point needs clvl n, so one point per level from clvl 2 is legal.
	early := Build{Name: "a", Class: "paladin", Rows: rows(2, "Might", "Might", "Might", "Might", "Might")}
	if vs := LintBuild(ts, early); has(vs, RuleCap, "Might") {
		t.Fatalf("5th point at clvl 6 is legal (cap 6), got %v", vs)
	}
	// a block of 3 at clvl 2 needs clvl 3.
	block := Build{Name: "b", Class: "paladin", Rows: []Row{{Clvl: 2, Skills: []Spend{{Skill: "Might", Points: 3}}}}}
	vs := LintBuild(ts, block)
	if !has(vs, RuleCap, "Might") {
		t.Fatalf("3 points at clvl 2 must break the cap: %v", vs)
	}
	for _, v := range vs {
		if v.Rule == RuleCap && v.Late != 1 {
			t.Errorf("late = %d, want 1", v.Late)
		}
	}
	// Second build, other class: Static Field (req 6) second point at clvl 6 breaks, at clvl 7 holds.
	sorc := func(l int) Build {
		return Build{Name: "s", Class: "sorceress", Rows: []Row{{Clvl: 2, Skills: []Spend{{Skill: "Charged Bolt", Points: 1}}}, {Clvl: 6, Skills: []Spend{{Skill: "Static Field", Points: 1}}}, {Clvl: l, Skills: []Spend{{Skill: "Static Field", Points: 1}}}}}
	}
	if !has(LintBuild(ts, sorc(6)), RuleCap, "Static Field") || has(LintBuild(ts, sorc(7)), RuleCap, "Static Field") {
		t.Error("Static Field 2nd point: clvl 6 must break, clvl 7 must pass")
	}
}

func TestStatQuestNotCreditedEarly(t *testing.T) {
	ts := fixtureTables()
	// 6 stat points at clvl 2 exceed 5; the Lam Esen 5 must not be credited there.
	b := Build{Name: "a", Class: "paladin", Rows: []Row{{Clvl: 2, Str: 6}}}
	if vs := LintBuild(ts, b); !has(vs, RuleStats, "stat-points") {
		t.Error("6 stat points at clvl 2 pass")
	}
	b = Build{Name: "a", Class: "paladin", Rows: []Row{{Clvl: 20, Str: 5*19 + 5}}}
	if vs := LintBuild(ts, b); has(vs, RuleStats, "stat-points") {
		t.Errorf("Lam Esen is credited at clvl 20: %v", vs)
	}
}

func TestHotkeyRulesB9B10(t *testing.T) {
	ts := fixtureTables()
	b := Build{Name: "a", Class: "sorceress", Rows: rows(2, "Charged Bolt", "Charged Bolt"),
		Uses: []Use{{"Static Field", 6, "hotkey"}, {"Charged Bolt", 1, "main attack"}, {"Attack", 1, "main attack"}}}
	vs := LintBuild(ts, b)
	if !has(vs, RuleUnbought, "Static Field") || !has(vs, RuleEarly, "Charged Bolt") || len(vs) != 2 {
		t.Errorf("want B9 Static Field and B10 Charged Bolt only, got %v", vs)
	}
	b.Uses = []Use{{"Charged Bolt", 2, "hotkey"}}
	if vs := LintBuild(ts, b); len(vs) != 0 {
		t.Errorf("hotkey from its first point: %v", vs)
	}
}
