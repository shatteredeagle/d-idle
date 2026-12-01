package plandata_test

import (
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/leveler"
)

// hammerunlock (user decision Gate A, 2026-11-30): Blessed Hammer is not gated behind Andariel; Skills.txt gives it at
// clvl 18 (prerequisite Holy Bolt). Source: Arreat Summit via docs/research/community-builds-2026-11-30.md, not verified
// live. Two Hammer builds: the default v2 table and the Hammerdin guide table. Fist of the Heavens keeps its boss gate.
func TestBlessedHammerNotGatedBehindAndariel(t *testing.T) {
	u, err := leveler.LoadUnlocks("paladin", "")
	if err != nil {
		t.Fatal(err)
	}
	nothing := leveler.NewProgress() // no quest, no boss
	if !u.Unlocked("Blessed Hammer", nothing, 18) {
		t.Error("Blessed Hammer is locked at clvl 18 with no boss fired")
	}
	if u.Unlocked("Fist of the Heavens", nothing, 18) {
		t.Error("Fist of the Heavens lost its Andariel gate (out of scope for Gate A)")
	}
	for _, name := range []string{leveler.PaladinV2, "paladin_hammerdin_guide"} {
		b, err := leveler.LoadBuild(name, "")
		if err != nil {
			t.Fatal(err)
		}
		// The hero followed the table up to clvl 17 and now holds the points of the clvl 18 rows.
		h := leveler.Have{Level: 18, Skills: map[string]int{}}
		for _, r := range b.Rows {
			for _, sk := range r.Skills {
				if r.Clvl < 18 {
					h.Skills[sk.Skill] += sk.Points
				} else if r.Clvl == 18 {
					h.SkillPts += sk.Points
				}
			}
		}
		got := false
		for _, a := range u.Plan(b, h, nil, nil, nothing) {
			if a.Kind == leveler.KindSkill && a.Skill == "Blessed Hammer" {
				got = true
			}
		}
		if !got {
			t.Errorf("%s: plan at clvl 18 without Andariel does not spend on Blessed Hammer", name)
		}
	}
	if !combat.Playable("Blessed Hammer") {
		t.Error("the skill chooser cannot select Blessed Hammer (combat.Playable false)")
	}
}
