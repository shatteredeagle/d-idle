package plandata_test

import (
	"encoding/json"
	"io/fs"
	"slices"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/plandata"
)

// profileBuilds names the catalogue builds whose plan tables a combat profile plays (card skb-paladin-dead). A profile
// with no entry here is not checked; add it with its build. Paladin only: the Sorceress profiles list fallback ladders (Fire Bolt, armors) that no one table spends points on.
var profileBuilds = map[string][]string{
	"paladin":                {"paladin_hammerdin"},
	"paladin/hammerdin":      {"paladin_hammerdin"},
	"paladin/hammerdin_zeal": {"paladin_zeal_start"},
}

// learnedSkills lists every skill the build's plan tables ever spend a point on.
func learnedSkills(t *testing.T, cat *plandata.CatalogDoc, buildID string) map[string]bool {
	t.Helper()
	got := map[string]bool{}
	found := false
	for _, b := range cat.Builds {
		if b.ID != buildID {
			continue
		}
		found = true
		for _, tbl := range b.Tables {
			raw, err := fs.ReadFile(plandata.FS, "build-"+tbl+".json")
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Rows []struct {
					Skills []struct {
						Skill string `json:"skill"`
					} `json:"skills"`
				} `json:"rows"`
			}
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatalf("%s: %v", tbl, err)
			}
			for _, r := range doc.Rows {
				for _, s := range r.Skills {
					got[s.Skill] = true
				}
			}
		}
	}
	if !found {
		t.Fatalf("catalogue has no build %q", buildID)
	}
	return got
}

// profileSkills lists the skills a profile can pick: ranked attacks, auras, buffs and move rows. It skips the basic
// Attack, Avoid entries and skills the capability table blocks (refused on purpose, not dead).
func profileSkills(p *combat.Profile) []string {
	var names []string
	for _, b := range p.Bands {
		names = append(names, b.Attack...)
		for _, a := range b.Aura {
			names = append(names, a.Name)
		}
	}
	for _, a := range p.Aura {
		names = append(names, a.Name)
	}
	for _, g := range p.Buffs {
		names = append(names, g...)
	}
	for _, m := range p.Moves {
		names = append(names, m.Name)
	}
	var out []string
	for _, n := range names {
		if n == "Attack" || slices.Contains(p.Avoid, n) || combat.Blocked(n) || slices.Contains(out, n) {
			continue
		}
		out = append(out, n)
	}
	return out
}

// A profile must name only skills its plan tables learn: a skill no table spends a point on is dead data (the friends'
// Paladin example named Thorns and Holy Shield and could never cast them).
func TestProfileSkillsAreLearned(t *testing.T) {
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, p := range combat.Profiles() {
		builds, ok := profileBuilds[p.ProfileID()]
		if !ok {
			continue
		}
		seen++
		learned := map[string]bool{}
		for _, b := range builds {
			for s := range learnedSkills(t, cat, b) {
				learned[s] = true
			}
		}
		for _, s := range profileSkills(&p) {
			if !learned[s] {
				t.Errorf("profile %s names %q but no plan table of %v learns it", p.ProfileID(), s, builds)
			}
		}
	}
	if seen != len(profileBuilds) {
		t.Errorf("checked %d profiles, want %d (profile id renamed?)", seen, len(profileBuilds))
	}
}
