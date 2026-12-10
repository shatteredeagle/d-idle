package task_test

import (
	"context"
	"strings"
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

func hopWorld3(caster, town, word bool) *act3Game {
	g := newAct3(true, 30)
	g.W.Caster, g.W.Potions = caster, 10
	g.W.Items[task.ItemOrbSmashed] = 1
	g.W.WPs[task.Durance3] = true
	if !town {
		g.at(task.Durance3)
	}
	if word {
		g.stage[task.QGuardian] = task.StageCleared
	}
	return g
}

func runA3PortalHop(t *testing.T, g *act3Game) {
	t.Helper()
	ex := task.NewExecutor(g, g)
	plan := fixedPlanner{task.Plan{ID: "quest." + task.QAct3Done, Group: task.QAct3Done, Nodes: task.Handler(task.QAct3Done)}}
	for i := 0; i < 6 && g.W.Act < 4; i++ {
		if _, err := ex.Tick(context.Background(), plan); err != nil {
			t.Fatal(err)
		}
	}
}

func a3FoughtMephisto(g *act3Game) bool { return pos(g.Log, "kill:"+task.BossMephisto) >= 0 }

// First kill, then a restart (new game, w.Killed empty): the hero's quest word says the first kill is done, so the
// portal is taken with no second fight, from Durance 3 at once and from town after walking back (V decomp62).
// Paladin and Sorceress worlds; the hop reads no class data.
func TestAct3HopAfterRestartUsesQuestWord(t *testing.T) {
	for _, caster := range []bool{false, true} {
		for _, town := range []bool{false, true} {
			g := hopWorld3(caster, town, true)
			runA3PortalHop(t, g)
			if g.W.Act != 4 || a3FoughtMephisto(g) {
				t.Errorf("caster %v town %v: act %d a3FoughtMephisto %v log %v", caster, town, g.W.Act, a3FoughtMephisto(g), g.Log)
			}
		}
	}
}

// No first kill in the word and none in this game: the hop group fights, it never takes a portal that is not there.
func TestAct3HopNeedsFirstKill(t *testing.T) {
	for _, caster := range []bool{false, true} {
		g := hopWorld3(caster, false, false)
		runA3PortalHop(t, g)
		if !a3FoughtMephisto(g) || strings.Contains(strings.Join(g.Log, " "), "interact:red portal") && g.W.Act != 4 {
			t.Errorf("caster %v: act %d log %v", caster, g.W.Act, g.Log)
		}
	}
}

// Already in Act 4: the hop group has nothing to do.
func TestAct3HopAlreadyInAct4(t *testing.T) {
	g := hopWorld3(false, true, true)
	g.W.Act = 4
	g.at(task.Fortress)
	runA3PortalHop(t, g)
	if len(g.Log) != 0 {
		t.Errorf("log %v", g.Log)
	}
}
