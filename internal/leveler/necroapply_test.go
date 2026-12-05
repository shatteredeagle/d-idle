package leveler

import (
	"os"
	"strings"
	"testing"
)

// walkTable replays a table row by row against the prerequisite and level rule of prereq_test.go (S: skills.txt) and
// returns the points per skill at clvl 30. A row spends one level point plus any quest-tagged points.
func walkTable(t *testing.T, name string) map[string]int {
	t.Helper()
	lb, err := LoadBuild(name, "")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]int{}
	for _, r := range lb.Rows {
		if r.Clvl > 30 {
			break
		}
		level := 0
		for _, s := range r.Skills {
			if !fakeRule(s.Skill, r.Clvl, have) {
				t.Errorf("%s clvl %d: %s is not legal here (have %v)", name, r.Clvl, s.Skill, have)
			}
			have[s.Skill] += s.Points
			if s.Quest == "" {
				level += s.Points
			}
		}
		if level > 1 {
			t.Errorf("%s clvl %d: %d level points in one row", name, r.Clvl, level)
		}
	}
	return have
}

// SME review 2026-11-27, confidence high: the bonespear table has no respec, so Iron Maiden and Bone Wall points are
// dead unless a profile row casts them; rows 15 and 16 go to Teeth. Card necroboss (2026-12-05): the bonespear profile now
// casts Iron Maiden on a boss or elite (when eliteOrBoss, key F7; TestIronMaidenRowsAreData in internal/combat), so row 12
// buys exactly one Iron Maiden point; Bone Wall stays dead. Second build: the summoner default must stay legal and keep its own points.
func TestBonespearTableNoDeadPoints(t *testing.T) {
	got := walkTable(t, "necromancer_leveling_normal30")
	if got["Iron Maiden"] != 1 || got["Bone Wall"] != 0 {
		t.Errorf("Iron Maiden %d (want the one cast point) Bone Wall %d (want 0, dead)", got["Iron Maiden"], got["Bone Wall"])
	}
	if got["Teeth"] != 13 {
		t.Errorf("Teeth %d points, want 13", got["Teeth"])
	}
	if got["Bone Spear"] != 10 || got["Corpse Explosion"] != 6 { // SME review 2026-11-27, medium: rows 22-27 follow the main attack
		t.Errorf("Bone Spear %d Corpse Explosion %d, want 10 and 6", got["Bone Spear"], got["Corpse Explosion"])
	}
	sum := 0
	for _, n := range got {
		sum += n
	}
	if sum != 33 { // 29 level points (clvl 2..30) + Den, Radament, Izual x2
		t.Errorf("total points %d, want 33", sum)
	}
	sum = 0
	for _, n := range walkTable(t, "necromancer_summoner_normal30") {
		sum += n
	}
	if sum != 33 {
		t.Errorf("summoner total points %d, want 33", sum)
	}
}

// SME review 2026-11-27, confidence high: the class doc must not promise a Might desert merc in Normal or Hell.
func TestNecromancerDocMercAura(t *testing.T) {
	raw, err := os.ReadFile("../../docs/classes/necromancer.md")
	if err != nil {
		t.Skip(err)
	}
	s := string(raw)
	if strings.Contains(s, "Desert Mercenary: Might for") || !strings.Contains(s, "Defiance in Normal and Hell, Might only in Nightmare") {
		t.Error("docs/classes/necromancer.md merc aura claim is not the SME-corrected one")
	}
}
