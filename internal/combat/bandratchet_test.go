package combat

import (
	"encoding/json"
	"slices"
	"sort"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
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
	"necromancer_summoner_normal30|Corpse Explosion":  "summoner profile has one Teeth band, no Corpse Explosion: necroband TASK-75217",
	"necromancer_summoner_endgame90|Corpse Explosion": "same profile gap as summoner_normal30: necroband TASK-75217",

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
