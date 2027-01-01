package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

func TestShrineWanted(t *testing.T) {
	cases := []struct {
		kind string
		n    ShrineNeed
		want bool
	}{
		{"health", ShrineNeed{Class: d2.Sorceress, LifePct: 60, ManaPct: 100}, true},
		{"health", ShrineNeed{Class: d2.Sorceress, LifePct: 90, ManaPct: 100}, false},
		{"mana", ShrineNeed{Class: d2.Sorceress, LifePct: 100, ManaPct: 30}, true},
		{"mana", ShrineNeed{Class: d2.Barbarian, Level: 5, LifePct: 100, ManaPct: 30}, false}, // below manaFromClvl 6: no mana need
		{"mana", ShrineNeed{Class: d2.Barbarian, Level: 6, LifePct: 100, ManaPct: 30}, true},  // SL takes mana shrines from clvl 6
		{"mana", ShrineNeed{Class: d2.Sorceress, Level: 1, LifePct: 100, ManaPct: 30}, true},
		{"refilling", ShrineNeed{Class: d2.Barbarian, Level: 5, LifePct: 100, ManaPct: 10}, false},
		{"refilling", ShrineNeed{Class: d2.Barbarian, Level: 6, LifePct: 100, ManaPct: 10}, true},
		{"refilling", ShrineNeed{Class: d2.Barbarian, Level: 5, LifePct: 70, ManaPct: 10}, true},
		{"refilling", ShrineNeed{Class: d2.Sorceress, LifePct: 100, ManaPct: 10}, true},
		{"experience", ShrineNeed{Class: d2.Paladin, LifePct: 100, ManaPct: 100}, true},
		{"experience", ShrineNeed{Class: d2.Paladin, LifePct: 100, ManaPct: 100, XPBuffLeftS: 120}, false},
		{"healthWell", ShrineNeed{Class: d2.Paladin, LifePct: 50, ManaPct: 100}, true},
		{"manaWell", ShrineNeed{Class: d2.Sorceress, LifePct: 100, ManaPct: 50}, true},
		{"health", ShrineNeed{Class: d2.Paladin, LifePct: 10, ManaPct: 100, BossNear: true}, false}, // never at a boss
	}
	for i, c := range cases {
		got, err := ShrineWanted(c.kind, c.n)
		if err != nil || got != c.want {
			t.Errorf("case %d %s %+v: got %v err %v, want %v", i, c.kind, c.n, got, err, c.want)
		}
	}
	if _, err := ShrineWanted("gem", ShrineNeed{Class: d2.Paladin}); err == nil {
		t.Error("unknown kind accepted")
	}
	if _, err := ShrineWanted("health", ShrineNeed{Class: d2.Class(99)}); err == nil {
		t.Error("unknown class accepted")
	}
}
