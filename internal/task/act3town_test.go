package task_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/task"
	"d2lod-bot/internal/task/sim"
)

// portalGame records what the hero interacts with (the sim has no red portal).
type portalGame struct {
	*sim.Game
	objects []string
}

func (g *portalGame) Interact(_ context.Context, object string) error {
	g.objects = append(g.objects, object)
	return nil
}

// Mephisto is dead but the hero stands in town (a chores trip after the kill): the Act 3 hop walks back to
// Durance 3 (town portal or route) before the red portal. Paladin and Sorceress worlds; the hop reads no class data.
func TestAct3HopKilledInTownReturnsToDurance3(t *testing.T) {
	for _, caster := range []bool{false, true} {
		g := &portalGame{Game: sim.New(true)}
		g.W.Caster, g.W.Act, g.W.InTown, g.W.Level, g.W.Potions = caster, 3, true, 30, 10
		g.W.Killed[task.BossMephisto] = true
		ex := task.NewExecutor(g, g)
		plan := fixedPlanner{task.Plan{ID: "quest." + task.QAct3Done, Group: task.QAct3Done, Nodes: task.Handler(task.QAct3Done)}}
		for i := 0; i < 4 && len(g.objects) == 0; i++ {
			if _, err := ex.Tick(context.Background(), plan); err != nil {
				t.Fatal(err)
			}
		}
		if g.W.Area != task.Durance3 || len(g.objects) != 1 || g.objects[0] != "red portal" {
			t.Errorf("caster %v: area %v interacted %v, want Durance 3 then the red portal", caster, g.W.Area, g.objects)
		}
	}
}
