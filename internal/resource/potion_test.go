package resource

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// TASK-76225: a need-1 build carries one mana column (hp hp hp mp, SoloLeveling Barbarian.Start.js:108, V); a need-0
// build keeps four healing columns. The need is injected, so the test does not read classtraits.json.
func TestColsForNeedOneManaColumn(t *testing.T) {
	hp, mp := PotionLife, PotionMana
	cases := []struct {
		need, level int
		want        [4]Potion
	}{
		{1, 6, [4]Potion{hp, hp, hp, mp}},
		{1, 30, [4]Potion{hp, hp, hp, mp}},
		{0, 6, [4]Potion{hp, hp, hp, hp}},
		{0, 30, [4]Potion{hp, hp, hp, hp}},
		{2, 6, [4]Potion{hp, hp, mp, mp}},
	}
	for _, c := range cases {
		if got := colsForNeed(c.need, c.level); got != c.want {
			t.Errorf("need %d clvl %d: %v want %v", c.need, c.level, got, c.want)
		}
	}
}

// PlanFor follows the class manaNeed row for every class: the belt is colsForNeed of it, no class check.
func TestPlanForFollowsManaNeed(t *testing.T) {
	for c := d2.Amazon; c <= d2.Assassin; c++ {
		for _, lv := range []int{6, 20, 40} {
			if got, want := PlanFor(c, lv).Cols, colsForNeed(ManaNeed(c), lv); got != want {
				t.Errorf("%v clvl %d: %v want %v", c, lv, got, want)
			}
		}
	}
}
