package combat

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/plandata"
)

// Card necroband (TASK-75217): for every Necromancer build table, the main_attack at clvl 1-30 must be in the attack
// list of the profile band active at that clvl (the necromancer slice of TestBandRatchet, which walks to clvl 90).
// necroKnownGaps lists the exceptions as "build|skill"; it is empty because the summoner profile got a Corpse
// Explosion band. V: gaps measured with `go test ./internal/combat -run NecroBand`, nothing ran in a game.
var necroKnownGaps = map[string]string{}

const necroTables = 12

// bandGaps returns "build|skill" -> first clvl in 1..maxClvl where the plan attack is in no active band, for every
// plan table of the class (all of plandata, not only gear.Builds: the opt-in and SoloLeveling tables count), and the
// tables walked. A table without main_attack has no plan attack to compare (the SoloLeveling ones are
// TestBandRatchetSL's); it still counts as walked.
func bandGaps(t *testing.T, class string, maxClvl int) (map[string]int, int) {
	t.Helper()
	i := slices.IndexFunc(allClasses, func(c d2.Class) bool { return classKey(c) == class })
	if i < 0 {
		t.Fatalf("unknown class %q", class)
	}
	files, err := fs.Glob(plandata.FS, "build-*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no plan tables: %v", err)
	}
	gaps := map[string]int{}
	n := 0
	for _, f := range files {
		raw, err := plandata.FS.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Class  string            `json:"class"`
			Combat string            `json:"combat"`
			Main   []gear.MainAttack `json:"main_attack"`
		}
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if b.Class != class {
			continue
		}
		n++
		name := strings.TrimSuffix(strings.TrimPrefix(f, "build-"), ".json")
		pr, err := LookupProfile(allClasses[i], Build(b.Combat))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for clvl := 1; clvl <= maxClvl; clvl++ {
			for _, m := range b.Main {
				if clvl < m.From || clvl > m.Until {
					continue
				}
				got := pr.AttackNames(clvl, func(s string) bool { return s == m.Skill })
				if k := name + "|" + m.Skill; !slices.Contains(got, m.Skill) {
					if _, seen := gaps[k]; !seen {
						gaps[k] = clvl
					}
				}
			}
		}
	}
	return gaps, n
}

func TestNecroBandRatchet(t *testing.T) {
	gaps, n := bandGaps(t, "necromancer", 30)
	if n != necroTables {
		t.Errorf("walked %d necromancer tables, want %d (update necroTables when a table is added)", n, necroTables)
	}
	for k, clvl := range gaps {
		if _, ok := necroKnownGaps[k]; !ok {
			t.Errorf("plan attack %s (from clvl %d) is in no profile band; fix the profile or list it in necroKnownGaps", k, clvl)
		}
	}
	for k, why := range necroKnownGaps {
		if _, ok := gaps[k]; !ok {
			t.Errorf("necroKnownGaps entry %q now agrees (%s): delete the line", k, why)
		}
	}
}

// Two builds of the class (bonespear, summoner) plus the Sorceress: the summoner's Corpse Explosion attack from
// clvl 15 sits in a band, and the walk is not Sorceress-shaped.
func TestNecroBandTwoBuilds(t *testing.T) {
	for _, c := range []struct {
		class, build string
		cls          d2.Class
		clvl         int
		skill        string
	}{
		{"necromancer", "summoner", d2.Necromancer, 15, "Corpse Explosion"},
		{"necromancer", "bonespear", d2.Necromancer, 18, "Bone Spear"},
		{"sorceress", "", d2.Sorceress, 1, ""},
	} {
		if c.skill == "" {
			if gaps, n := bandGaps(t, c.class, 30); n == 0 {
				t.Errorf("%s: no tables walked (gaps %v)", c.class, gaps)
			}
			continue
		}
		pr, err := LookupProfile(c.cls, Build(c.build))
		if err != nil {
			t.Fatalf("%s: %v", c.build, err)
		}
		got := pr.AttackNames(c.clvl, func(s string) bool { return s == c.skill || s == "Teeth" })
		if !slices.Contains(got, c.skill) {
			t.Errorf("%s clvl %d: attack list %s lacks %s", c.build, c.clvl, strings.Join(got, ","), c.skill)
		}
	}
	if _, err := LookupProfile(d2.Necromancer, "no_such_build"); err == nil {
		t.Error("unknown necromancer build did not error")
	}
}
