package combat

import (
	"encoding/json"
	"io/fs"
	"slices"
	"sort"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/plandata"
)

// Card slband-ratchet (TASK-75304): for every plan table with a main_attack, the skill the plan attacks with at a
// clvl must sit in the attack list of the class profile band that is active when that skill is the one bought. A
// disagreement is allowed only through knownGaps, which names the card that closes it. The test fails both ways: a
// new gap is unlisted, and a listed gap that now agrees is stale, so the closing card must delete its line.
//
// V (read in this branch): the main_attack builds are gear.Builds(); the gaps below were measured with
// `go test ./internal/combat -run TestBandRatchet`, nothing ran in a game.

// knownGaps keys are "build|skill"; the value says why and which card closes it ("none" = no card filed yet).
var knownGaps = map[string]string{
	"sololeveling_amazon_javazon|Throw":                  "Throw is the unarmed start, no profile band; card amazonlauncher: profile bands are hero data, see card TASK-75521 result",
	"sololeveling_amazon_leveling|Throw":                 "Throw is the unarmed start, no profile band; card amazonlauncher: profile bands are hero data, see card TASK-75521 result",
	"sololeveling_amazon_start|Throw":                    "Throw is the unarmed start, no profile band; card amazonlauncher: profile bands are hero data, see card TASK-75521 result",
	"sololeveling_amazon_witchyzon|Throw":                "Throw is the unarmed start, no profile band; card amazonlauncher: profile bands are hero data, see card TASK-75521 result",
	"sololeveling_amazon_javazon|Lightning Bolt":         "bought at clvl 12, the profile band starts at clvl 14; card amazonlauncher: profile bands are hero data, see card TASK-75521 result",
	"sololeveling_amazon_leveling|Lightning Bolt":        "bought at clvl 12, the profile band starts at clvl 14; card amazonlauncher: profile bands are hero data, see card TASK-75521 result",
	"amazon_bow_normal30|Throw":                          "Throw is the unarmed start, no profile band: none",
	"amazon_javelin_normal30|Throw":                      "Throw is the unarmed start, no profile band: none",
	"druid_tornado_endgame90|Raven":                      "Raven is a summon, no profile attack band: none",
	"paladin_hammerdin_endgame90|Smite":                  "clvl 1 only, the Smite band starts at clvl 2: none",
	"paladin_hammerdin_zeal_endgame90|Smite":             "clvl 1 only, the Smite band starts at clvl 2: none",
	"assassin_fireblast_normal30|Wake of Fire Sentry":    "sentry traps are not attack bands, the assassin profile has one Fire Trauma band: none",
	"assassin_fireblast_normal30-v2|Wake of Fire Sentry": "same as assassin_fireblast_normal30: none",
	"assassin_sentry_endgame90|Charged Bolt Sentry":      "sentry traps are not attack bands: none",
	"assassin_sentry_endgame90|Lightning Sentry":         "sentry traps are not attack bands: none",
	"sorceress_blizzard_endgame90|Ice Blast":             "blizzard profile has no Ice Blast band below clvl 26: none",
	"sorceress_blizzard_endgame90|Glacial Spike":         "blizzard profile has no Glacial Spike band below clvl 26: none",
	"sorceress_blizzard_endgame90|Blizzard":              "Blizzard band starts at clvl 26, plan from 24: none",
}

var allClasses = []d2.Class{d2.Amazon, d2.Sorceress, d2.Necromancer, d2.Paladin, d2.Barbarian, d2.Druid, d2.Assassin}

// planGaps returns "build|skill" -> first clvl where the plan attack is in no active profile band, for every build.
func planGaps(t *testing.T) (map[string]int, map[string]bool) {
	t.Helper()
	gaps := map[string]int{}
	classes := map[string]bool{}
	for _, name := range gear.Builds() {
		raw, err := gear.BuildJSON(name)
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Class  string `json:"class"`
			Combat string `json:"combat"`
		}
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(allClasses, func(c d2.Class) bool { return classKey(c) == b.Class })
		if i < 0 {
			t.Fatalf("%s: unknown class %q", name, b.Class)
		}
		pr, err := LookupProfile(allClasses[i], Build(b.Combat))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		classes[b.Class] = true
		for clvl := 1; clvl <= 90; clvl++ {
			m, err := gear.MainAttackAt(name, clvl)
			if err != nil {
				continue
			}
			got := pr.AttackNames(clvl, func(n string) bool { return n == m.Skill })
			if k := name + "|" + m.Skill; !slices.Contains(got, m.Skill) {
				if _, seen := gaps[k]; !seen {
					gaps[k] = clvl
				}
			}
		}
	}
	return gaps, classes
}

func TestBandRatchet(t *testing.T) {
	gaps, classes := planGaps(t)
	if len(classes) < 5 {
		t.Errorf("only %d classes covered: %v", len(classes), classes)
	}
	var keys []string
	for k := range gaps {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, ok := knownGaps[k]; !ok {
			t.Errorf("plan attack %s (from clvl %d) is in no profile band; fix the profile or list it in knownGaps with its card", k, gaps[k])
		}
	}
	for k, why := range knownGaps {
		if _, ok := gaps[k]; !ok {
			t.Errorf("knownGaps entry %q now agrees with its profile (%s): delete the line", k, why)
		}
	}
}

// Two classes, one of them not the Sorceress, are inside the walk (the five classes are all covered above); an
// unknown class or profile id is an error, never a fallback.
func TestBandRatchetCoversClasses(t *testing.T) {
	_, classes := planGaps(t)
	for _, c := range []string{"sorceress", "necromancer", "barbarian", "druid", "paladin", "amazon", "assassin"} {
		if !classes[c] {
			t.Errorf("class %s has no main_attack build in the walk", c)
		}
	}
	if _, err := LookupProfile(d2.Barbarian, "no_such_build"); err == nil {
		t.Error("unknown build did not error")
	}
}

// Card slband-sltables (TASK-75342): the 32 build-sololeveling_*.json files have no main_attack, so the plan attack
// is derived from their rows (nothing is added to the data). At each clvl the plan attack is the attack-kind skill
// (bolt, ground, melee or charged in the class skill table, not blocked) holding the most points bought up to that
// clvl; a tie goes to the skill bought first. The profile named by the file's combat key must list it in the band
// active when exactly the skills with points are known. S: "most points" is a stand-in for SoloLeveling's own
// attack choice (its per-phase AttackSkill config is in docs/probes/sololeveling-rowbyrow-*), so a gap here is a
// question for the closing card, not a verdict. Quest rows count like any other row.
//
// V (read in this branch): the gap keys were measured with `go test ./internal/combat -run TestBandRatchetSL`; the
// reason texts after the key are U (the skill is in no active band, why was not traced) except the two with a card.

// slKnownGaps keys are "build|skill", values name the closing card ("none" = no card filed yet).
var slKnownGaps = map[string]string{
	"sololeveling_barbarian_start|Double Swing":       "plan swings Double Swing from clvl 6, profile band starts at 18: TASK-75208",
	"sololeveling_druid_start|Molten Boulder":         "SL casts Molten Boulder first at clvl 6 to 12, our band lists Firestorm first (audit B3): TASK-75307",
	"sololeveling_assassin_start|Wake of Fire Sentry": "sentry traps are not attack bands: none",
	"sololeveling_barbarian_frenzy|Bash":              "frenzy profile has no Bash band at clvl 6: none",
	"sololeveling_druid_fury|Feral Rage":              "no Feral Rage band in the fury profile: none",
	"sololeveling_druid_rabies|Feral Rage":            "no Feral Rage band in the rabies profile: none",
	"sololeveling_druid_rabies|Rabies":                "no Rabies band in the rabies profile: none",
	"sololeveling_necromancer_bone|Corpse Explosion":  "same profile gap as the main_attack walk: necroband TASK-75217",
	"sololeveling_necromancer_poison|Poison Dagger":   "no Poison Dagger band in the poison profile: none",
	"sololeveling_paladin_start|Sacrifice":            "no Sacrifice band in the start profile: none",
	"sololeveling_sorceress_blizzballer|Fire Ball":    "no Fire Ball band in the profile: none",
	"sololeveling_sorceress_cold|Ice Blast":           "no Ice Blast band below the profile's Blizzard start: none",
	"sololeveling_sorceress_start|Blizzard":           "Blizzard band starts at clvl 26, plan from 28 (profile unknown at this clvl): none",
}

// slAuditAttack are plan attacks the rows cannot show (SoloLeveling's per-phase AttackSkill choice, read in the
// audit docs, S): build -> clvl range -> skill that must be FIRST in the active band's known attack list.
var slAuditAttack = []struct {
	build       string
	from, until int
	skill       string
}{
	{"sololeveling_druid_start", 6, 12, "Molten Boulder"}, // docs/probes/sololeveling-rowbyrow-druid-2026-12-21.md B3
}

type slRow struct {
	Clvl   int `json:"clvl"`
	Skills []struct {
		Skill  string `json:"skill"`
		Points int    `json:"points"`
	} `json:"skills"`
}

// slGaps returns "build|skill" -> first clvl where the derived plan attack is in no active band, the classes seen
// and the number of files walked.
func slGaps(t *testing.T) (map[string]int, map[string]bool, int) {
	t.Helper()
	files, err := fs.Glob(plandata.FS, "build-sololeveling_*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no sololeveling tables: %v", err)
	}
	db := loadClassData()
	gaps := map[string]int{}
	classes := map[string]bool{}
	for _, f := range files {
		raw, err := plandata.FS.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Build  string  `json:"build"`
			Class  string  `json:"class"`
			Combat string  `json:"combat"`
			Rows   []slRow `json:"rows"`
		}
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if strings.Contains(string(raw), `"main_attack"`) {
			// card amazonlauncher (one-time cross-lane exception, coordinator 2026-12-23): a table with main_attack is
			// walked by TestBandRatchet, not by this derived-plan walk.
			continue
		}
		i := slices.IndexFunc(allClasses, func(c d2.Class) bool { return classKey(c) == b.Class })
		if i < 0 {
			t.Fatalf("%s: unknown class %q", f, b.Class)
		}
		pr, err := LookupProfile(allClasses[i], Build(b.Combat))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		classes[b.Class] = true
		pts := map[string]int{}
		var order []string
		next := 0
		for clvl := 1; clvl <= 90; clvl++ {
			for next < len(b.Rows) && b.Rows[next].Clvl <= clvl {
				for _, s := range b.Rows[next].Skills {
					if pts[s.Skill] == 0 {
						order = append(order, s.Skill)
					}
					pts[s.Skill] += s.Points
				}
				next++
			}
			for _, a := range slAuditAttack {
				if a.build != b.Build || clvl < a.from || clvl > a.until {
					continue
				}
				got := pr.AttackNames(clvl, func(n string) bool { return pts[n] > 0 })
				got = slices.DeleteFunc(got, func(n string) bool { return pts[n] == 0 })
				if k := b.Build + "|" + a.skill; len(got) == 0 || got[0] != a.skill {
					if _, seen := gaps[k]; !seen {
						gaps[k] = clvl
					}
				}
			}
			best := ""
			for _, n := range order {
				m, ok := db.skills[n]
				if !ok || Blocked(n) || (m.Kind != KindBolt && m.Kind != KindGround && m.Kind != KindMelee && m.Kind != KindCharged) {
					continue
				}
				if best == "" || pts[n] > pts[best] {
					best = n
				}
			}
			if best == "" {
				continue
			}
			got := pr.AttackNames(clvl, func(n string) bool { return pts[n] > 0 })
			if k := b.Build + "|" + best; !slices.Contains(got, best) {
				if _, seen := gaps[k]; !seen {
					gaps[k] = clvl
				}
			}
		}
	}
	return gaps, classes, len(files)
}

func TestBandRatchetSL(t *testing.T) {
	gaps, classes, n := slGaps(t)
	// 32 files globbed but 6 classes walked: the four Amazon tables carry main_attack now (card amazonlauncher), TestBandRatchet walks them.
	if n != 32 || len(classes) != 6 {
		t.Errorf("walk covers %d files and %d classes, want 32 files (the card says 34, the directory holds 32) and 6 classes (Amazon is walked by TestBandRatchet)", n, len(classes))
	}
	var keys []string
	for k := range gaps {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, ok := slKnownGaps[k]; !ok {
			t.Errorf("SL plan attack %s (from clvl %d) is in no profile band; fix the profile or list it in slKnownGaps with its card", k, gaps[k])
		}
	}
	for k, why := range slKnownGaps {
		if _, ok := gaps[k]; !ok {
			t.Errorf("slKnownGaps entry %q now agrees with its profile (%s): delete the line", k, why)
		}
	}
}
