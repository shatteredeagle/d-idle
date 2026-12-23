package leveler

import (
	"strings"
	"testing"

	"d2lod-bot/internal/danger"
	"d2lod-bot/internal/gearscore"
	"d2lod-bot/internal/power"
)

func TestPowerMarginTwoClasses(t *testing.T) {
	m, err := power.NewModel(danger.DefaultParams())
	if err != nil {
		t.Fatal(err)
	}
	pk := power.Pack{MLvl: 8, Mons: []power.Mon{{Life: 60, Def: 30, ToHit: 100, Dmg: 14}, {Life: 60, Def: 30, ToHit: 100, Dmg: 14, Ranged: true}}}
	for _, c := range []struct {
		class, arch, build string
		base               power.Hero
		weapon             bool
	}{
		{"Sorceress", "caster", "sololeveling_sorceress_start", power.Hero{Class: "Sorceress", Level: 8, MaxLife: 90, MaxMana: 120, Defence: 20, MeasuredDPS: 14, Potions: 6}, false},
		{"Barbarian", "bruiser", "sololeveling_barbarian_start", power.Hero{Class: "Barbarian", Level: 8, MaxLife: 200, Defence: 60, DmgMin: 6, DmgMax: 6, AR: 90, Potions: 6}, true},
	} {
		a, err := m.P.Archetype(c.arch)
		if err != nil {
			t.Fatal(err)
		}
		var mp gearscore.MarginProvider
		mp, err = newPowerMargin(m, c.base, a, pk)
		if err != nil {
			t.Fatal(err)
		}
		h := gearscore.Hero{Class: c.class, Build: c.build, Level: 8}
		worn := gearscore.Item{Slot: "body", Defense: 20, Life: 5}
		good := gearscore.Item{Slot: "body", Defense: 60, Life: 30, Resist: [4]int{15, 15, 15, 0}}
		if c.weapon {
			worn = gearscore.Item{Slot: "weapon", AvgDamage: 6}
			good = gearscore.Item{Slot: "weapon", AvgDamage: 16, MaxDmg: 4}
		}
		same, _ := mp.ItemMargin(h, worn, &worn)
		up, e1 := mp.ItemMargin(h, good, &worn)
		// the hero wearing the good piece trades it for the worn one
		mp2, err := newPowerMargin(m, c.base.Swap(gearDeltaOf(&worn), gearDeltaOf(&good)), a, pk)
		if err != nil {
			t.Fatal(err)
		}
		down, e2 := mp2.ItemMargin(h, worn, &good)
		if e1 != nil || e2 != nil {
			t.Fatal(e1, e2)
		}
		if same != 0 || up <= 0 || down >= 0 {
			t.Errorf("%s: same %v up %v down %v", c.class, same, up, down)
		}
		if _, err := mp.ItemMargin(gearscore.Hero{Class: "Necromancer"}, good, &worn); err == nil || !strings.Contains(err.Error(), "Necromancer") {
			t.Errorf("%s: wrong class error %v", c.class, err)
		}
	}
}
