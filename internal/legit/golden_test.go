package legit

import (
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/data"
)

// Golden saves: newest valid backups of the play sandboxes, copied read-only on 2026-11-28 into a lab corpus dir
// ($D2LEGIT_CORPUS; tools/ci/check.sh forbids .d2s files in the tree, so they are not committed). sorc.d2s
// Sorceress clvl 8, necro.d2s Necromancer clvl 8, paladin.d2s the Paladin clvl 19 the pal19 clone was seeded from.
// Zero writes on all three (sandbox image without lab verbs). Without the corpus or the tables the tests skip.
var golden = []string{"sorc.d2s", "necro.d2s", "paladin.d2s"}

// realTables loads the extracted tables of the user's own install ($D2BOT_TABLES, else the d2bot data cache);
// CI and public forks have none and skip.
func realTables(t *testing.T) Tables {
	t.Helper()
	dir := os.Getenv("D2BOT_TABLES")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "share", "d2bot", "cache", "tables")
	}
	db, err := data.Load(dir)
	if err != nil {
		t.Skipf("no extracted game tables: %v", err)
	}
	return TablesOf(db)
}

func readSave(t *testing.T, name string) *d2s.File {
	t.Helper()
	dir := os.Getenv("D2LEGIT_CORPUS")
	if dir == "" {
		t.Skip("no golden save corpus: set D2LEGIT_CORPUS")
	}
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	f, err := d2s.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestGoldenSavesClean(t *testing.T) {
	tb := realTables(t)
	for _, name := range golden {
		r, err := ValidateSave(tb, readSave(t, name).Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if r.Count(Impossible) != 0 || r.Count(Unsupported) != 0 || r.Count(Unchecked) != 0 {
			t.Errorf("%s: %s %+v", name, r.Summary(), r.Findings)
		}
	}
}

// Mutants of the golden saves, made with the d2s setters in memory: each must be caught as impossible by its rule.
func TestGoldenMutants(t *testing.T) {
	tb := realTables(t)
	for _, name := range golden {
		base := readSave(t, name)
		h0, _ := FromSave(base.Bytes())
		c, _ := tb.class(h0.ClassID)
		skills := tb.classSkills(c.Code)
		mutants := []struct {
			name string
			mut  func(f *d2s.File) bool
			rule string
		}{
			{"level without points or experience", func(f *d2s.File) bool { return f.SetLevel(f.Level()+1) == nil }, "H4"},
			{"skill point above the budget", func(f *d2s.File) bool {
				v, _ := f.Stat(skillPts)
				return f.SetStat(skillPts, v+1) == nil
			}, "P3"},
			{"stat point above the budget", func(f *d2s.File) bool {
				v, _ := f.Stat(statPts)
				return f.SetStat(statPts, v+1) == nil
			}, "P1"},
			{"prerequisite broken", func(f *d2s.File) bool {
				for _, s := range skills {
					if f.SkillLevel(s.ID) == 0 {
						continue
					}
					for _, k := range s.ReqSkills {
						for _, p := range skills {
							if k != "" && p.Key == k && f.SkillLevel(p.ID) > 0 {
								n := f.SkillLevel(p.ID)
								v, _ := f.Stat(skillPts)
								return f.SetSkillLevel(p.ID, 0) == nil && f.SetStat(skillPts, v+uint32(n)) == nil
							}
						}
					}
				}
				return false
			}, "P4"},
			{"purse over the cap", func(f *d2s.File) bool { return f.SetStat(statGold, uint32(PursePerLevel*f.Level()+1)) == nil }, "G1"},
		}
		for _, m := range mutants {
			f := base.Clone()
			if !m.mut(f) {
				t.Logf("%s: %s not applicable", name, m.name)
				continue
			}
			r, err := ValidateSave(tb, f.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if !r.Has(m.rule, Impossible) {
				t.Errorf("%s %s: not caught by %s: %+v", name, m.name, m.rule, r.Findings)
			}
		}
	}
}
