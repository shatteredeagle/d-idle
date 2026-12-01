package plandata_test

import (
	"encoding/json"
	"strings"
	"testing"

	capdata "d2lod-bot/data/capabilities"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

// Data legs of the free respec (docs/design/respec-2026-11-30.md 2.3, slice 1): every enabled step must point at a
// real same-class table, hold a legal pool of exactly the level points, and re-plan to that pool after a reset.

type respecCaps struct {
	Skills map[string]struct {
		Class     string   `json:"class"`
		ReqLevel  *int     `json:"reqLevel"`
		ReqSkills []string `json:"reqSkills"`
		Delivery  struct {
			Driver string `json:"driver"`
		} `json:"delivery"`
	} `json:"skills"`
}

func loadRespecCaps(t *testing.T) respecCaps {
	t.Helper()
	var c respecCaps
	if err := json.Unmarshal(capdata.JSON, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// stepTables returns every shipped table with at least one respec step.
func stepTables(t *testing.T) map[string]*leveler.Build {
	t.Helper()
	ents, err := plandata.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*leveler.Build{}
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), "build-") || e.Name() == plandata.CatalogFile {
			continue
		}
		raw, _ := plandata.FS.ReadFile(e.Name())
		b, err := leveler.ParseBuild(raw)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		if len(b.RespecSteps) > 0 {
			out[b.Name] = b
		}
	}
	return out
}

func TestRespecSteps(t *testing.T) {
	caps := loadRespecCaps(t)
	tables := stepTables(t)
	if tables["sorceress_fire_normal30"] == nil {
		t.Fatalf("sorceress_fire_normal30 has no respec step: %v", tables)
	}
	for name, src := range tables {
		for _, s := range src.RespecSteps {
			if !s.Enabled {
				continue
			}
			to, err := leveler.LoadBuild(s.To, "")
			if err != nil {
				t.Errorf("%s: target %q: %v", name, s.To, err)
				continue
			}
			after, err := s.After(to, src.Class)
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			if last := src.Rows[len(src.Rows)-1].Clvl; last < s.AtClvl {
				t.Errorf("%s: source ends at clvl %d before the respec at %d", name, last, s.AtClvl)
			}
			pts, total := map[string]int{}, 0
			for _, sp := range after.Rows[0].Skills {
				pts[sp.Skill] += sp.Points
				if sp.Quest == "" {
					total += sp.Points
				}
			}
			if total != s.AtClvl-1 {
				t.Errorf("%s: pool is %d level points, clvl %d grants %d", name, total, s.AtClvl, s.AtClvl-1)
			}
			stats := 0
			for _, v := range s.Stats {
				stats += v
			}
			if stats != 5*(s.AtClvl-1) {
				t.Errorf("%s: stats %d, clvl %d grants %d", name, stats, s.AtClvl, 5*(s.AtClvl-1))
			}
			for _, sp := range s.Pool {
				c, ok := caps.Skills[sp.Skill]
				switch {
				case !ok || c.Class != src.Class:
					t.Errorf("%s: pool skill %q is not a %s skill", name, sp.Skill, src.Class)
					continue
				case c.ReqLevel == nil || *c.ReqLevel > s.AtClvl:
					t.Errorf("%s: pool skill %q needs a level above %d", name, sp.Skill, s.AtClvl)
				case sp.Points > min(20, s.AtClvl-*c.ReqLevel+1):
					t.Errorf("%s: pool skill %q x%d is above the per-level cap", name, sp.Skill, sp.Points)
				}
				for _, pre := range c.ReqSkills {
					if pts[pre] == 0 {
						t.Errorf("%s: pool skill %q lacks prerequisite %q", name, sp.Skill, pre)
					}
				}
			}
			// (e): an enabled step into a table whose main attack the combat engine cannot cast is a bug
			var raw struct {
				Main []struct {
					Skill string `json:"skill"`
				} `json:"main_attack"`
			}
			f, _ := plandata.FS.ReadFile("build-" + s.To + ".json")
			if err := json.Unmarshal(f, &raw); err != nil || len(raw.Main) == 0 {
				t.Errorf("%s: target %q has no main_attack (%v)", name, s.To, err)
			}
			for _, m := range raw.Main {
				if caps.Skills[m.Skill].Delivery.Driver == "none" {
					t.Errorf("%s: target main attack %q has driver none", name, m.Skill)
				}
			}
		}
	}
}

// Sorceress fire to Blizzard at clvl 26 (Normal): after the reset the planner rebuilds the pool, Blizzard included.
func TestRespecFireToBlizzardReplan(t *testing.T) {
	caps := loadRespecCaps(t)
	src, err := leveler.LoadBuild("sorceress_fire_normal30", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(src.RespecSteps) != 1 {
		t.Fatalf("steps %+v", src.RespecSteps)
	}
	step := src.RespecSteps[0]
	to, err := leveler.LoadBuild(step.To, "")
	if err != nil {
		t.Fatal(err)
	}
	after, err := step.After(to, src.Class)
	if err != nil {
		t.Fatal(err)
	}
	// Reset at clvl 26 with Den and Radament paid: 125 stat points, 27 skill points (25 level + 2 quest).
	h := leveler.Have{Level: 26, StatPts: 125, SkillPts: 27, QuestPts: 2, Skills: map[string]int{},
		Req: func(n string) []string { return caps.Skills[n].ReqSkills }}
	var skills = map[string]int{}
	var stat [4]int
	for _, a := range after.Plan(h, nil, nil) {
		if a.Kind == leveler.KindStat {
			stat[a.Attr]++
		} else {
			skills[a.Skill]++
		}
	}
	if stat != [4]int{43, 0, 82, 0} {
		t.Errorf("stats %v", stat)
	}
	want := map[string]int{"Ice Bolt": 1, "Frozen Armor": 1, "Static Field": 1, "Frost Nova": 1, "Warmth": 1, "Teleport": 1,
		"Ice Blast": 12, "Glacial Spike": 5, "Blizzard": 3, "Telekinesis": 1}
	for k, v := range want {
		if skills[k] != v {
			t.Errorf("%s: %d points, want %d", k, skills[k], v)
		}
	}
	n := 0
	for _, v := range skills {
		n += v
	}
	if n != 27 {
		t.Errorf("%d skill points planned, want 27: %v", n, skills)
	}
}

// The Normal-30 invariants of TestNormalTablesSpendEveryQuestPoint (29 level points, every quest point paid) hold for
// the path the hero really takes: the allocation after the reset (EffectiveRows) of every table with an enabled
// Normal step before clvl 30. A table without such a step has no effective path of its own (rows unchanged).
func TestEffectiveRowsNormalQuestPoints(t *testing.T) {
	want := map[string]int{"den_of_evil": 1, "radament": 1, "izual": 2}
	n := 0
	for name, src := range stepTables(t) {
		rows, reset, err := leveler.EffectiveRows(src, "normal", func(to string) (*leveler.Build, error) { return leveler.LoadBuild(to, "") })
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if reset < 0 || rows[reset].Clvl >= 30 {
			continue
		}
		n++
		level, quest := 0, map[string]int{}
		for _, r := range rows[reset:] {
			if r.Clvl > 30 {
				break
			}
			for _, s := range r.Skills {
				if s.Quest == "" {
					level += s.Points
				} else {
					quest[s.Quest] += s.Points
				}
			}
		}
		if level != 29 {
			t.Errorf("%s: %d level points by clvl 30 after the respec, want 29", name, level)
		}
		for q, w := range want {
			if quest[q] != w {
				t.Errorf("%s: quest %s buys %d after the respec, want %d", name, q, quest[q], w)
			}
		}
	}
	if n == 0 {
		t.Fatal("no table with an enabled Normal respec step before clvl 30")
	}
	// second build: a table with no step keeps its own rows
	pal, err := leveler.LoadBuild("paladin-normal30", "")
	if err != nil {
		t.Fatal(err)
	}
	if rows, reset, err := leveler.EffectiveRows(pal, "normal", nil); err != nil || reset != -1 || len(rows) != len(pal.Rows) {
		t.Errorf("paladin: %d rows reset %d err %v", len(rows), reset, err)
	}
}

// The second build: no respec row means nothing changes. The Blizzard endgame table (enabled false) and a Paladin
// table never act, whatever the state.
func TestRespecOtherBuildsUnaffected(t *testing.T) {
	tables := stepTables(t)
	st := leveler.RespecState{Clvl: 60, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}
	for _, n := range []string{"paladin-normal30", "paladin_hammerdin_endgame90", "sorceress_blizzard_endgame90", "necromancer_leveling_normal30"} {
		b, err := leveler.LoadBuild(n, "")
		if err != nil {
			t.Fatal(err)
		}
		if tables[b.Name] != nil {
			t.Errorf("%s unexpectedly has respec steps", n)
		}
		if d := b.NextRespec(st); d.Step != nil || d.Ask || len(d.Missed) != 0 {
			t.Errorf("%s: %+v", n, d)
		}
	}
	// the fire table acts exactly at 26 in Normal
	fire, _ := leveler.LoadBuild("sorceress_fire_normal30", "")
	if d := fire.NextRespec(leveler.RespecState{Clvl: 25, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}); d.Step != nil {
		t.Errorf("clvl 25: %+v", d)
	}
	if d := fire.NextRespec(leveler.RespecState{Clvl: 26, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}); d.Step == nil {
		t.Errorf("clvl 26: %+v", d)
	}
}
