package data

import (
	"sort"
	"strings"
	"testing"
)

func TestLinkMonsterShooters(t *testing.T) {
	mons := []*Monster{
		{Key: "shaman", SkillNames: []string{"Resurrect", "ShamanFire"}},
		{Key: "archer", Missiles: []string{"arrow"}, Ranged: true},
		{Key: "spitter", Missiles: []string{"goospit1"}},
		{Key: "zombie", SkillNames: []string{"Resurrect"}},
		{Key: "npc", NPC: true, Missiles: []string{"rogue1"}},
	}
	skills := []*Skill{{Key: "Resurrect"}, {Key: "shamanfire", FiresMissile: true}}
	linkMonsterShooters(mons, skills)
	want := map[string]bool{"shaman": true, "archer": true, "spitter": true, "zombie": false, "npc": false}
	for _, m := range mons {
		if m.Shooter() != want[m.Key] {
			t.Errorf("%s: Shooter %v", m.Key, m.Shooter())
		}
	}
}

// Every enabled row of the real monstats that has a missile slot or a missile-firing skill is a Shooter (and the
// four Fallen Shamans are among them). Skipped without an install. V offline against the stock 1.14d tables.
func TestRealMonsterShooters(t *testing.T) {
	db := realDB(t)
	var typed []string
	for _, m := range db.Monsters {
		if !m.Enabled {
			continue
		}
		if (len(m.Missiles) > 0 || m.Shoots) && !m.NPC && !m.Shooter() {
			t.Errorf("%s has a missile attack but is not a Shooter", m.Key)
		}
		if m.Shooter() && !m.Ranged {
			typed = append(typed, m.Key)
		}
	}
	sort.Strings(typed)
	t.Logf("typed by data (rangedtype blank): %s", strings.Join(typed, " "))
	by := map[string]*Monster{}
	for _, m := range db.Monsters {
		by[m.Key] = m
	}
	for _, k := range []string{"fallenshaman1", "fallenshaman2", "fallenshaman3", "fallenshaman4", "fetishshaman1", "corruptrogue3", "bloodraven", "unraveler1", "andariel"} {
		if m := by[k]; m == nil || !m.Shooter() {
			t.Errorf("%s not a shooter", k)
		}
	}
	for _, k := range []string{"zombie1", "fallen1", "goatman1", "sandleaper1"} {
		if m := by[k]; m == nil || m.Shooter() {
			t.Errorf("%s must stay melee", k)
		}
	}
}
