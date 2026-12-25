package combat

import (
	"slices"
	"testing"

	"d2lod-bot/internal/d2"
)

// Card manapoints: a Necromancer that knows Bone Spear uses it at any level (the learned skill gates it, not clvl 18);
// the Amazon profile, the unchanged control, still picks as before.
func TestBoneSpearBandNotLevelGated(t *testing.T) {
	necro := ProfileFor(d2.Necromancer, Build("bonespear"))
	knowsSpear := func(n string) bool { return n == "Bone Spear" }
	for _, clvl := range []int{6, 12, 17, 18, 29} {
		got := necro.AttackNames(clvl, knowsSpear)
		if len(got) == 0 || got[0] != "Bone Spear" {
			t.Errorf("necromancer clvl %d: %v, want Bone Spear first", clvl, got)
		}
	}
	if got := necro.AttackNames(12, func(string) bool { return false }); slices.Contains(got, "Bone Spear") {
		t.Errorf("necromancer without the skill: %v, Bone Spear must stay out", got)
	}
	if got := necro.AttackNames(30, func(n string) bool { return n == "Bone Spirit" || n == "Bone Spear" }); got[0] != "Bone Spirit" {
		t.Errorf("necromancer clvl 30 with Bone Spirit: %v, want Bone Spirit first", got)
	}

	ama := ProfileFor(d2.Amazon, BuildBlizzard)
	known := func(n string) bool { return n == "Multiple Shot" }
	if got := ama.AttackNames(17, known); slices.Contains(got, "Multiple Shot") {
		t.Errorf("amazon clvl 17: %v, the clvl 18 Multiple Shot band must still be level-gated", got)
	}
	if got := ama.AttackNames(18, known); !slices.Contains(got, "Multiple Shot") {
		t.Errorf("amazon clvl 18: %v, want the Multiple Shot band", got)
	}
}
