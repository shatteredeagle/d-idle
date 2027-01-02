package town

import (
	"slices"
	"testing"
)

func kvMap(kv []any) map[string]any {
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return m
}

// Two builds: the skills come from the game's list, so the same formatter serves both and no class is named in code.
func TestBossStartKVTwoBuilds(t *testing.T) {
	cases := []struct {
		name   string
		in     BossStartIn
		skills string
		slot   string
		item   string
	}{
		{"barbarian", BossStartIn{
			Worn:      map[string]GearItem{"rArm": {Name: "Scepter", Full: "Sturdy Scepter of Fury", Quality: 4, ILvl: 12, Ident: true, Dur: 20, MaxDur: 24, Sockets: 0, Dmg: "6-15"}},
			Skills:    []SkillLevel{{"Double Swing", 6, 1}, {"Sword Mastery", 0, 0}, {"Mace Mastery", 3, 0}},
			Antidotes: 2, Rejuv: 1, TP: 7, Tome: true, TomeQty: 5,
		}, "Double Swing:6+1,Sword Mastery:0,Mace Mastery:3", "rArm", `Scepter q=magic "Sturdy Scepter of Fury" il=12 dur=20/24 sock=0 dmg=6-15`},
		{"sorceress", BossStartIn{
			Worn:   map[string]GearItem{"torso": {Name: "Quilted Armor", Quality: 2, Ident: true, Sockets: -1, Def: "8-11", StatDefence: 10}},
			Skills: []SkillLevel{{"Fire Bolt", 5, 0}, {"Warmth", 1, 0}},
		}, "Fire Bolt:5,Warmth:1", "torso", "Quilted Armor q=normal ac=8-11 def=10"},
	}
	for _, c := range cases {
		m := kvMap(BossStartKV(c.in))
		if m["skills"] != c.skills {
			t.Errorf("%s: skills %v, want %v", c.name, m["skills"], c.skills)
		}
		if m[c.slot] != c.item {
			t.Errorf("%s: %s %q, want %q", c.name, c.slot, m[c.slot], c.item)
		}
		for _, k := range []string{"packHP", "packMP", "antidotes", "rejuv", "tp", "tome", "tomeQty"} {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: missing %s", c.name, k)
			}
		}
	}
	if m := kvMap(BossStartKV(cases[0].in)); m["tomeQty"] != 5 || m["antidotes"] != 2 {
		t.Errorf("supplies %v", m)
	}
}

func TestGearItemUnidBroken(t *testing.T) {
	g := GearItem{Name: "Hand Axe", Quality: 4, Eth: true, Dur: 0, MaxDur: 28, Sockets: -1}
	if got, want := g.String(), "Hand Axe q=magic unid eth dur=0/28"; got != want {
		t.Errorf("got %q want %q", got, want)
	}
	if !slices.Contains([]string{"low", "normal", "superior", "magic", "set", "rare", "unique", "crafted", "q9"}, QualityName(9)) {
		t.Error("QualityName")
	}
}
