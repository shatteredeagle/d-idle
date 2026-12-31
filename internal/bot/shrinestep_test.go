package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

func shrineNames(class int) string {
	switch class {
	case 111:
		return "well"
	case 249:
		return "manashrine"
	case 2:
		return "Shrine" // random type: never taken
	}
	return ""
}

func obj(id uint32, class, x, y, mode int) d2.Unit {
	return d2.Unit{Type: d2.TypeObject, ID: id, Class: class, X: x, Y: y, Mode: mode}
}

func TestShrineTableLoads(t *testing.T) {
	tb, err := loadShrineTable()
	if err != nil || tb.Reach <= 0 || len(tb.KindsByObjectName) == 0 {
		t.Fatalf("%v %v", tb, err)
	}
}

// A well is taken when life is low, a mana object only by a class that spends mana, and never when used, out of reach,
// of an unknown or random kind, or tried twice. Two classes.
func TestShrinePick(t *testing.T) {
	hero := input.Point{X: 100, Y: 100}
	well := obj(1, 111, 110, 100, 0)
	mana := obj(2, 249, 105, 100, 0)
	cases := []struct {
		name  string
		class d2.Class
		life  int
		mana  int
		objs  []d2.Unit
		tries map[uint32]int
		want  uint32
	}{
		{"low life takes the well", d2.Paladin, 40, 100, []d2.Unit{well}, nil, 1},
		{"full life leaves it", d2.Paladin, 100, 100, []d2.Unit{well}, nil, 0},
		{"mana shrine for a caster", d2.Sorceress, 100, 20, []d2.Unit{mana}, nil, 2},
		{"mana shrine not for a melee class below clvl 6", d2.Barbarian, 100, 20, []d2.Unit{mana}, nil, 0},
		{"mana shrine for a melee class from clvl 6", d2.Barbarian, 100, 20, []d2.Unit{mana}, nil, 2},
		{"used well", d2.Paladin, 40, 100, []d2.Unit{obj(1, 111, 110, 100, 1)}, nil, 0},
		{"unknown mode -1 well is taken", d2.Paladin, 40, 100, []d2.Unit{obj(1, 111, 110, 100, -1)}, nil, 1},
		{"unknown mode -1 mana shrine for a caster", d2.Sorceress, 100, 20, []d2.Unit{obj(2, 249, 105, 100, -1)}, nil, 2},
		{"used mana shrine", d2.Sorceress, 100, 20, []d2.Unit{obj(2, 249, 105, 100, 2)}, nil, 0},
		{"unknown mode tried twice", d2.Paladin, 40, 100, []d2.Unit{obj(1, 111, 110, 100, -1)}, map[uint32]int{1: shrineTries}, 0},
		{"out of reach", d2.Paladin, 40, 100, []d2.Unit{obj(1, 111, 200, 100, 0)}, nil, 0},
		{"random shrine type unknown", d2.Paladin, 40, 100, []d2.Unit{obj(3, 2, 101, 100, 0)}, nil, 0},
		{"tried twice", d2.Paladin, 40, 100, []d2.Unit{well}, map[uint32]int{1: shrineTries}, 0},
		{"the nearer of two", d2.Sorceress, 40, 20, []d2.Unit{well, mana}, nil, 2},
	}
	levels := map[string]int{"mana shrine for a melee class from clvl 6": 6} // the others run below any manaFromClvl
	for _, c := range cases {
		u, _, ok, err := shrinePick(c.objs, shrineNames, c.tries, hero, ShrineNeed{Class: c.class, Level: levels[c.name], LifePct: c.life, ManaPct: c.mana})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if ok != (c.want != 0) || (ok && u.ID != c.want) {
			t.Fatalf("%s: got %d ok=%v, want %d", c.name, u.ID, ok, c.want)
		}
	}
}

func TestShrinePickUnknownClass(t *testing.T) {
	_, _, _, err := shrinePick([]d2.Unit{obj(1, 111, 110, 100, -1)}, shrineNames, nil, input.Point{X: 100, Y: 100}, ShrineNeed{Class: d2.Class(99), LifePct: 40})
	if err == nil {
		t.Fatal("unknown class must error")
	}
}
