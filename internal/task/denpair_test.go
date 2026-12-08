package task_test

import (
	"testing"

	"d2lod-bot/internal/task"
)

// Card denpair: the kit-less Den floor is opt-in. Unset (0) or the default 5 changes nothing; 1 is the SoloLeveling
// rule (a fresh hero with no portal and no potions enters the Den at clvl 1); 8 is the level part of the SoloPlay rule.
func TestDenNoKitFloorOverride(t *testing.T) {
	c := task.NormalAct1(task.Act1Options{})
	fresh := func(lvl, class, kit int) task.World {
		return task.World{Act: 1, Difficulty: "normal", Level: lvl, DenMinLevel: class, DenNoKitMinLevel: kit,
			Quests: map[string]task.QuestState{}}
	}
	for _, class := range []int{3, 5} { // melee and caster class floors
		for _, tc := range []struct {
			lvl, kit int
			den      bool
		}{
			{3, 0, false}, // zero-diff: unset keeps the constant 5
			{4, 0, false}, {5, 0, true},
			{4, 5, false}, {5, 5, true}, // the knob default
			{class, 1, true}, {class - 1, 1, false},
			{7, 8, false}, {8, 8, true},
		} {
			w := fresh(tc.lvl, class, tc.kit)
			if tc.kit == 8 {
				w.DenMinLevel = 8
			}
			if got := c.Plan(w, nil).Group == task.QDen; got != tc.den {
				t.Errorf("class floor %d clvl %d kit knob %d: den=%v, want %v", class, tc.lvl, tc.kit, got, tc.den)
			}
		}
	}
	w := fresh(1, 1, 1)
	if got := c.Plan(w, nil).Group; got != task.QDen {
		t.Errorf("treatment A: clvl 1 fresh hero plan group %q, want the Den", got)
	}
}
