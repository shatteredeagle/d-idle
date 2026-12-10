package task_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/task"
	"d2lod-bot/internal/task/sim"
)

// Mephisto is dead but the hero stands in town (a chores trip after the kill): the Act 3 hop walks back to
// Durance 3 (town portal or route) before the red portal. Paladin and Sorceress worlds; the hop reads no class data.
func TestAct3HopKilledInTownReturnsToDurance3(t *testing.T) {
	for _, caster := range []bool{false, true} {
		g := sim.New(true)
		g.W.Caster, g.W.Act, g.W.InTown, g.W.Level, g.W.Potions = caster, 3, true, 30, 10
		g.W.Killed[task.BossMephisto] = true
		ex := task.NewExecutor(g, g)
		plan := fixedPlanner{task.Plan{ID: "quest." + task.QAct3Done, Group: task.QAct3Done, Nodes: task.Handler(task.QAct3Done)}}
		for i := 0; i < 3 && g.W.Area != task.Durance3; i++ {
			if _, err := ex.Tick(context.Background(), plan); err != nil {
				t.Fatal(err)
			}
		}
		if g.W.Area != task.Durance3 || g.W.Act != 3 {
			t.Errorf("caster %v: area %v act %d, want back in Durance 3", caster, g.W.Area, g.W.Act)
		}
	}
}

// Not killed and in town: the hop still goes to Durance 3 and fights (a restarted bot has no red portal).
func TestAct3HopNotKilledGoesToFight(t *testing.T) {
	g := sim.New(true)
	g.W.Act, g.W.InTown, g.W.Level, g.W.Potions = 3, true, 30, 10
	ex := task.NewExecutor(g, g)
	plan := fixedPlanner{task.Plan{ID: "quest." + task.QAct3Done, Group: task.QAct3Done, Nodes: task.Handler(task.QAct3Done)}}
	for i := 0; i < 5 && !g.W.Killed[task.BossMephisto]; i++ {
		if _, err := ex.Tick(context.Background(), plan); err != nil {
			t.Fatal(err)
		}
	}
	if !g.W.Killed[task.BossMephisto] {
		t.Errorf("Mephisto not fought: area %v", g.W.Area)
	}
}
