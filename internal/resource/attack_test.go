package resource

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// manatrip4: an out-of-mana caster with no mana potion swings at danger 2 instead of backing off.
func TestAttackChoiceNoPotionMeleeAtDanger2(t *testing.T) {
	tu := DefaultTuning()
	for _, class := range []d2.Class{d2.Sorceress, d2.Necromancer} {
		mk := func(f func(*Input)) Input {
			in := Input{Life: 60, MaxLife: 60, Mana: 0, MaxMana: 45, Class: class, Level: 20, Hostiles: 3, PackDanger: 2,
				Skills: []Skill{bolt, staff}}
			f(&in)
			return in
		}
		for _, c := range []struct {
			name string
			in   Input
			want AttackKind
		}{
			{"danger 2, no potion: swing", mk(func(*Input) {}), Melee},
			{"potion in belt: old verdict", mk(func(i *Input) { i.Belt.MP = 1 }), Retreat},
			{"potion in pack: old verdict", mk(func(i *Input) { i.HaveMP = 1 }), Retreat},
			{"danger 3 still flees", mk(func(i *Input) { i.PackDanger = 3 }), Retreat},
			{"pack over the melee pack retreats", mk(func(i *Input) { i.Hostiles = 4 }), Retreat},
			{"hurt hero still retreats", mk(func(i *Input) { i.Life = 20 }), Retreat},
			{"no weapon skill", mk(func(i *Input) { i.Skills = []Skill{bolt} }), Retreat},
		} {
			if got := AttackChoice(c.in, tu).Kind; got != c.want {
				t.Errorf("%v %s: %v, want %v", class, c.name, got, c.want)
			}
		}
	}
}
