package combat

import (
	"slices"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// withBuffGroup swaps the shipped profile of a class for a test group and rows, restored on cleanup. This is the
// opt-in TEST FIXTURE of card buffbylevel: no shipped profile row carries buffLevels yet (the lab arm decides).
func withBuffGroup(t *testing.T, h *harness, groups [][]string, rows []BuffLevelRow) {
	t.Helper()
	snap, _ := h.f.snapFn()
	pr := h.f.profileFor(snap.Player)
	oldB, oldL := pr.Buffs, pr.BuffLevels
	pr.Buffs, pr.BuffLevels = groups, rows
	t.Cleanup(func() { pr.Buffs, pr.BuffLevels = oldB, oldL })
	if err := validateBuffLevels([]Profile{*pr}); err != nil {
		t.Fatal(err)
	}
}

// groupCasts runs one buff pass of a Sorceress holding Shiver Armor at shiver points and Frozen Armor at 5.
func sorcGroupCasts(t *testing.T, knob, shiver int) []string {
	t.Helper()
	h, w := armorCutSetup(t, 400)
	h.f.e.Tune.Combat.BuffByLevel = knob
	cat := necroCat()
	cat.Skills[40] = frozenArmorRow(true)
	cat.Skills[50] = &data.Skill{ID: 50, Key: "Shiver Armor", Name: "Shiver Armor", Mana: 11, ManaShift: 8, MinMana: 1}
	h.f.SetCatalog(cat)
	w.snap.Player.Skills = []d2.Skill{{ID: 40, Level: 5}, {ID: 50, Level: shiver}}
	h.f.SetHotkeys(map[int]string{40: "f2", 50: "f6"})
	withBuffGroup(t, h, [][]string{{"Shiver Armor", "Frozen Armor"}},
		[]BuffLevelRow{{Skill: "Shiver Armor", MinLevel: 5, Source: "U test fixture"}})
	buffNow(t, h)
	return w.casts
}

func TestBuffByLevelSorceressArmor(t *testing.T) {
	for _, c := range []struct {
		name         string
		knob, shiver int
		want         string
	}{
		{"knob off, low Shiver: list order", 0, 2, "f6"},
		{"knob off, high Shiver: list order", 0, 9, "f6"},
		{"knob on, Shiver under minLevel: next member", 1, 2, "f2"},
		{"knob on, Shiver at minLevel: list order", 1, 5, "f6"},
	} {
		if got := sorcGroupCasts(t, c.knob, c.shiver); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: casts %v, want [%s]", c.name, got, c.want)
		}
	}
}

func necroGroupCasts(t *testing.T, knob, boneArmor int) []string {
	t.Helper()
	h, w := newNecro(t)
	withBuffGroup(t, h, [][]string{{"Bone Armor", "Clay Golem"}},
		[]BuffLevelRow{{Skill: "Bone Armor", MinLevel: 3, Source: "U test fixture"}})
	h.f.e.Tune.Combat.BuffByLevel = knob
	w.snap.Player.Skills = []d2.Skill{{ID: idBoneArmor, Level: boneArmor}, {ID: idClay, Level: 1}}
	buffNow(t, h)
	return w.casts
}

func TestBuffByLevelNecromancerGroup(t *testing.T) {
	for _, c := range []struct {
		name       string
		knob, bone int
		want       string
	}{
		{"knob off, low Bone Armor: list order", 0, 2, "f3"},
		{"knob on, low Bone Armor: next member", 1, 2, "f8"},
		{"knob on, enough points: list order", 1, 3, "f3"},
	} {
		if got := necroGroupCasts(t, c.knob, c.bone); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: casts %v, want [%s]", c.name, got, c.want)
		}
	}
}

func TestValidateBuffLevels(t *testing.T) {
	base := Profile{Class: "sorceress", Build: "t", Buffs: [][]string{{"A", "B"}}}
	for name, rows := range map[string][]BuffLevelRow{
		"not in a group": {{Skill: "C", MinLevel: 2, Source: "U"}},
		"twice":          {{Skill: "A", MinLevel: 2, Source: "U"}, {Skill: "A", MinLevel: 3, Source: "U"}},
		"minLevel 0":     {{Skill: "A", MinLevel: 0, Source: "U"}},
		"no source":      {{Skill: "A", MinLevel: 2}},
	} {
		p := base
		p.BuffLevels = rows
		if validateBuffLevels([]Profile{p}) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := validateBuffLevels(Profiles()); err != nil {
		t.Fatal(err)
	}
}
