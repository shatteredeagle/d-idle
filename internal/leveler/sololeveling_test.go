package leveler

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"

	capdata "d2lod-bot/data/capabilities"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// Card slbuilds (docs/research/sololeveling-build-inventory-2026-12-06.md): every SoloLeveling build file is either a
// plan table that loads, resolves and can be picked by name, or a listed gap with its reason. The inventory is
// data/sololeveling-builds.json (names and numbers only; no code or text of the GPL-3.0 repository).

type slEntry struct {
	Class, Table, Status, Reason string
	TheirFile                    string `json:"their_file"`
}

func slInventory(t *testing.T) []slEntry {
	t.Helper()
	raw, err := os.ReadFile("../../data/sololeveling-builds.json")
	if err != nil {
		t.Fatal(err)
	}
	var inv struct{ Builds []slEntry }
	if err := json.Unmarshal(raw, &inv); err != nil {
		t.Fatal(err)
	}
	return inv.Builds
}

func slClass(name string) (d2.Class, bool) {
	for k := d2.Class(0); k < 7; k++ {
		if strings.EqualFold(k.String(), name) {
			return k, true
		}
	}
	return 0, false
}

type capSkills struct {
	Skills map[string]struct{ Class string }
}

func loadCaps(t *testing.T) capSkills {
	t.Helper()
	var c capSkills
	if err := json.Unmarshal(capdata.JSON, &c); err != nil || len(c.Skills) == 0 {
		t.Fatalf("capabilities.json: %v", err)
	}
	return c
}

// checkTable loads a table by its selector and checks everything a player's pick depends on: it parses, its class has a
// combat profile for its combat key, every row skill is a skill of that class in the capability table, and the
// selector is listed by TableNames.
func checkTable(t *testing.T, caps capSkills, sel string) *Build {
	t.Helper()
	b, err := LoadBuild(sel, "")
	if err != nil {
		t.Errorf("table %q does not load: %v", sel, err)
		return nil
	}
	found := false
	for _, n := range TableNames() {
		found = found || n == sel
	}
	if !found {
		t.Errorf("table %q is not in TableNames, so no picker lists it", sel)
	}
	c, ok := slClass(b.Class)
	if !ok {
		t.Errorf("table %q: unknown class %q", sel, b.Class)
		return b
	}
	if _, err := combat.LookupProfile(c, combat.Build(b.Combat)); err != nil {
		t.Errorf("table %q (%s): no combat profile for %q: %v", sel, b.Class, b.Combat, err)
	}
	for _, e := range foreignSkills(caps, sel, b) {
		t.Error(e)
	}
	return b
}

// foreignSkills names every row skill that is not a skill of the table's class in the capability table, with the table
// and the class in the message.
func foreignSkills(caps capSkills, sel string, b *Build) []string {
	var out []string
	for _, r := range b.Rows {
		for _, s := range r.Skills {
			if cs, ok := caps.Skills[s.Skill]; !ok || cs.Class != b.Class {
				out = append(out, fmt.Sprintf("table %q (%s) clvl %d: skill %q is not a %s skill in the capability table", sel, b.Class, r.Clvl, s.Skill, b.Class))
			}
		}
	}
	return out
}

// Every inventory line is accounted for: implemented ones are loadable, unproven, in the catalogue and picked by name;
// a gap has a reason and no table file; no sololeveling table is missing from the inventory.
func TestEverySoloLevelingBuildIsSelectableOrAListedGap(t *testing.T) {
	caps := loadCaps(t)
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	inv := slInventory(t)
	if len(inv) != 34 {
		t.Errorf("inventory lists %d build files, the repository has 34", len(inv))
	}
	listed := map[string]bool{}
	classes := map[string]int{}
	for _, e := range inv {
		classes[e.Class]++
		switch e.Status {
		case "implemented", "alias":
			listed[e.Table] = true
			b := checkTable(t, caps, e.Table)
			if b == nil {
				continue
			}
			if !b.Unproven {
				t.Errorf("table %q must carry the unproven flag (opt-in, never measured)", e.Table)
			}
			cb, err := cat.BuildForTable(e.Table)
			if err != nil || cb.Class != b.Class {
				t.Errorf("table %q is not on a catalogue card of its class: %v", e.Table, err)
			} else if !strings.HasPrefix(cb.ID, "sololeveling_") {
				t.Errorf("table %q sits on card %q, want a sololeveling_ card", e.Table, cb.ID)
			}
			if len(b.Rows) < 29 || b.Rows[0].Clvl != 2 || b.Rows[len(b.Rows)-1].Clvl != 30 {
				t.Errorf("table %q: rows %d, want clvl 2 to 30", e.Table, len(b.Rows))
			}
		case "not_implemented":
			if strings.TrimSpace(e.Reason) == "" || e.Table != "" {
				t.Errorf("%s: a gap needs a reason and no table, got table %q reason %q", e.TheirFile, e.Table, e.Reason)
			}
		default:
			t.Errorf("%s: status %q", e.TheirFile, e.Status)
		}
	}
	for c, n := range classes {
		if n < 3 {
			t.Errorf("class %s has %d build files in the inventory", c, n)
		}
	}
	ents, _ := fs.ReadDir(plandata.FS, ".")
	for _, e := range ents {
		n := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "build-"), ".json")
		if strings.HasPrefix(e.Name(), "build-sololeveling_") && !listed[n] {
			t.Errorf("table %q is not in data/sololeveling-builds.json", n)
		}
	}
}

// Every table of the catalogue, whatever its card, parses and names real skills of its class. A table the leveler cannot
// pick by name is a finding: each table file has a selector.
func TestEveryCatalogTableParsesAndResolves(t *testing.T) {
	caps := loadCaps(t)
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	selectorOf := map[string]string{} // table file stem -> selector
	for sel, f := range buildFiles {
		selectorOf[strings.TrimSuffix(strings.TrimPrefix(f, "build-"), ".json")] = sel
	}
	var tables []string
	for _, b := range cat.Builds {
		tables = append(tables, b.Tables...)
	}
	for _, u := range cat.Uncovered {
		tables = append(tables, u.Table)
	}
	if len(tables) < 60 {
		t.Fatalf("only %d catalogue tables", len(tables))
	}
	for _, tb := range tables {
		sel, ok := selectorOf[tb]
		if !ok {
			t.Errorf("catalogue table %q has no selector in the leveler (nobody can pick it by name)", tb)
			continue
		}
		checkTable(t, caps, sel)
	}
}

// An unknown or foreign skill in a table is an error that names the table and the class, never a silent fallback.
func TestUnknownOrForeignSkillIsReportedByTableAndClass(t *testing.T) {
	caps := loadCaps(t)
	b := &Build{Class: "paladin", Rows: []Row{{Clvl: 2, Skills: []SkillPts{{Skill: "Might", Points: 1}, {Skill: "Fire Bolt", Points: 1}, {Skill: "Hammer Time", Points: 1}}}}}
	got := foreignSkills(caps, "sololeveling_test", b)
	if len(got) != 2 {
		t.Fatalf("want the two bad skills reported, got %v", got)
	}
	for _, m := range got {
		if !strings.Contains(m, "sololeveling_test") || !strings.Contains(m, "paladin") {
			t.Errorf("message %q names neither the table nor the class", m)
		}
	}
}
