package plandata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type pointsTable struct {
	Rows []struct {
		Clvl   int `json:"clvl"`
		Skills []struct {
			Skill  string `json:"skill"`
			Points int    `json:"points"`
			Quest  string `json:"quest"`
		} `json:"skills"`
	} `json:"rows"`
}

// totals returns the skill points each skill holds by clvl 30, the level points and the quest points per quest tag.
func totals(t *testing.T, file string) (skill map[string]int, level int, quest map[string]int) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var tb pointsTable
	if err := json.Unmarshal(b, &tb); err != nil {
		t.Fatal(err)
	}
	skill, quest = map[string]int{}, map[string]int{}
	for _, r := range tb.Rows {
		if r.Clvl > 30 {
			break
		}
		for _, s := range r.Skills {
			skill[s.Skill] += s.Points
			if s.Quest != "" {
				quest[s.Quest] += s.Points
			} else {
				level += s.Points
			}
		}
	}
	return
}

// Normal quest skill points (quest-points.json, V): Den of Evil +1, Radament +1, Izual +2.
var normalQuestPoints = map[string]int{"den_of_evil": 1, "radament": 1, "izual": 2}

// Known gaps, not fixed here (2026-11-30 audit): tables that still carry fewer quest points than quest-points.json
// grants. The Druid and Necromancer Normal tables are fixed and must stay at the full 33.
var questGaps = map[string]map[string]int{
	"build-amazon_bow_normal30.json":         {"den_of_evil": 1, "radament": 1, "izual": 2},
	"build-amazon_javelin_normal30.json":     {"den_of_evil": 1, "radament": 1, "izual": 2},
	"build-assassin_fireblast_normal30.json": {"izual": 1},
	"build-barbarian_melee_normal30.json":    {"izual": 1},
	"build-paladin-normal30-v2.json":         {"izual": 2},
	"build-paladin-normal30.json":            {"den_of_evil": 1, "radament": 1, "izual": 2},
	"build-paladin-zealot-lite.json":         {"izual": 2},
	"build-sorceress_fire_normal30.json":     {"radament": 1, "izual": 2},
	"build-sorceress_normal30.json":          {"radament": 1, "izual": 2},
}

// Every clvl-30 Normal table buys its 29 level points and the quest points the game pays; a table that leaves one
// unspent wastes it. questGaps lists the tables not fixed yet (the value is how many points each quest is short).
func TestNormalTablesSpendEveryQuestPoint(t *testing.T) {
	files, _ := filepath.Glob("build-*.json")
	n := 0
	for _, f := range files {
		if !strings.Contains(f, "normal30") && !strings.Contains(f, "zealot-lite") && !strings.Contains(f, "ce1") {
			continue
		}
		n++
		_, level, quest := totals(t, f)
		if level != 29 {
			t.Errorf("%s: %d level points by clvl 30, want 29", f, level)
		}
		gap := questGaps[f]
		for q, want := range normalQuestPoints {
			if got := quest[q] + gap[q]; got != want {
				t.Errorf("%s: quest %s buys %d points (known gap %d), quest-points.json pays %d", f, q, quest[q], gap[q], want)
			}
		}
	}
	if n < 10 {
		t.Fatalf("only %d tables matched", n)
	}
	for _, f := range []string{"build-druid_fire_normal30.json", "build-necromancer_summoner_normal30.json", "build-necromancer_leveling_normal30.json"} {
		if _, ok := questGaps[f]; ok {
			t.Errorf("%s is fixed and must not be in questGaps", f)
		}
	}
}

// Guide-consensus allocation (docs/research/guides-druid-necromancer-2026-11-30.md, D2R guides, classic U).
func TestDruidNecromancerGuideConsensusAllocation(t *testing.T) {
	d, _, _ := totals(t, "build-druid_fire_normal30.json")
	// Fissure (Eruption) 19 like Icy Veins, Firestorm 12 (Den, Radament, 2 Izual), nothing in Oak Sage, Arctic Blast, Cyclone Armor.
	for k, want := range map[string]int{"Eruption": 19, "Firestorm": 12, "Molten Boulder": 2, "Oak Sage": 0, "Arctic Blast": 0, "Cyclone Armor": 0} {
		if d[k] != want {
			t.Errorf("druid %s: %d points at clvl 30, want %d", k, d[k], want)
		}
	}
	if sum(d) != 33 {
		t.Errorf("druid buys %d skill points, want 33", sum(d))
	}
	s, _, _ := totals(t, "build-necromancer_summoner_normal30.json")
	// Corpse Explosion stays at 5 and the mages at 8: the ce1 candidate pair is a pending live A/B (leveler/necrocorpse_test.go).
	for k, want := range map[string]int{"Corpse Explosion": 5, "Teeth": 1, "Raise Skeleton": 8, "Skeleton Mastery": 8, "Raise Skeletal Mage": 8} {
		if s[k] != want {
			t.Errorf("summoner %s: %d points at clvl 30, want %d", k, s[k], want)
		}
	}
	if sum(s) != 33 {
		t.Errorf("summoner buys %d skill points, want 33", sum(s))
	}
	b, _, _ := totals(t, "build-necromancer_leveling_normal30.json")
	if b["Bone Spear"] != 10 || sum(b) != 33 {
		t.Errorf("bone: Bone Spear %d (want 10), total %d (want 33)", b["Bone Spear"], sum(b))
	}
}

func sum(m map[string]int) (n int) {
	for _, v := range m {
		n += v
	}
	return
}
