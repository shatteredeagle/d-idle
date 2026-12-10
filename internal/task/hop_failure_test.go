package task_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/task"
	"d2lod-bot/internal/task/sim"
)

// hopGame is the sim hero with a scripted boatman: take decides whether a talk really sails (the dialog worked),
// err is what a missing NPC or a dialog that did not match returns. Paladin and Sorceress differ only in the Caster
// flag of the world (the hop reads no class data).
type hopGame struct {
	*sim.Game
	err   error
	take  bool
	talks []string
}

func (g *hopGame) Talk(ctx context.Context, npc, pick string) error {
	g.talks = append(g.talks, npc+":"+pick+":"+map[bool]string{true: "town", false: "field"}[g.W.InTown])
	if g.err != nil {
		return g.err
	}
	if g.take {
		g.W.Act++
		g.W.Area = task.Area(0)
	}
	return nil
}

func newHop(caster bool, act int, inTown bool) *hopGame {
	g := &hopGame{Game: sim.New(true), take: true}
	g.W.Caster, g.W.Act, g.W.InTown, g.W.Level = caster, act, inTown, 30
	return g
}

func tickN(t *testing.T, ex *task.Executor, group string, n int) task.Result {
	t.Helper()
	plan := fixedPlanner{task.Plan{ID: "quest." + group, Group: group, Nodes: task.Handler(group)}}
	var r task.Result
	for i := 0; i < n; i++ {
		var err error
		if r, err = ex.Tick(context.Background(), plan); err != nil {
			t.Fatal(err)
		}
		if r.Outcome == task.OutBlocked {
			break
		}
	}
	return r
}

// Warriv: the hero is in the field after the kill; the hop walks home first, talks once in town, and reads done
// only from the world's act.
func TestAct1HopGoesHomeThenSails(t *testing.T) {
	for _, caster := range []bool{false, true} { // Paladin, Sorceress
		g := newHop(caster, 1, false)
		g.MarkDone(task.QAndariel)
		ex := task.NewExecutor(g, g)
		ex.Now = func() time.Time { return time.Unix(1000, 0) }
		tickN(t, ex, task.QAct1Done, 3)
		if len(g.talks) != 1 || g.talks[0] != "Warriv:go east:town" || g.W.Act != 2 {
			t.Errorf("caster %v: talks %v act %d (want one Warriv talk in town, act 2)", caster, g.talks, g.W.Act)
		}
	}
}

// A missing NPC or a dialog row that is not there: the step fails, is retried up to MaxFails and then the group is
// blocked with the reason (the planner reads ex.Blocked and moves on); the act never reads 2.
func TestAct1HopMissingBoatmanBlocksTheGroup(t *testing.T) {
	for _, caster := range []bool{false, true} {
		g := newHop(caster, 1, true)
		g.MarkDone(task.QAndariel)
		g.err = task.Errorf(task.KindNotFound, "open Warriv: not in view")
		ex := task.NewExecutor(g, g)
		ex.Now = func() time.Time { return time.Unix(1000, 0) }
		r := tickN(t, ex, task.QAct1Done, 20)
		why, blocked := ex.Blocked(task.QAct1Done)
		if r.Outcome != task.OutBlocked || !blocked || !strings.Contains(why, "Warriv") || g.W.Act != 1 {
			t.Errorf("caster %v: outcome %v blocked %v why %q act %d", caster, r.Outcome, blocked, why, g.W.Act)
		}
	}
}

// A stuck dialog: the talk returns clean but the boat is not taken (the row click missed). A clean Do is no proof; the
// step is retried and then parked, never counted as done.
func TestHopTalkThatDoesNotSailIsNotDone(t *testing.T) {
	for _, hop := range []struct {
		group string
		act   int
		ready func(g *hopGame)
	}{
		{task.QAct1Done, 1, func(g *hopGame) { g.MarkDone(task.QAndariel) }},
		{task.QAct2Done, 2, func(g *hopGame) { g.MarkDone(task.QDuriel); g.MarkDone(task.QAct2Word) }},
	} {
		for _, caster := range []bool{false, true} {
			g := newHop(caster, hop.act, true)
			g.take = false
			hop.ready(g)
			ex := task.NewExecutor(g, g)
			ex.Now = func() time.Time { return time.Unix(1000, 0) }
			r := tickN(t, ex, hop.group, 20)
			if r.Outcome != task.OutBlocked || g.W.Act != hop.act {
				t.Errorf("%s caster %v: outcome %v act %d, want blocked in act %d (talks %v)", hop.group, caster, r.Outcome, g.W.Act, hop.act, g.talks)
			}
		}
	}
}

// No hop talk happens while the kill is not recorded: Warriv before Andariel, Meshif before Tyrael's and Jerhyn's lines.
func TestHopsDoNotTalkBeforeTheirQuest(t *testing.T) {
	for _, caster := range []bool{false, true} {
		g := newHop(caster, 1, true)
		tickN(t, task.NewExecutor(g, g), task.QAct1Done, 3)
		g2 := newHop(caster, 2, true)
		tickN(t, task.NewExecutor(g2, g2), task.QAct2Done, 3)
		for _, tk := range append(g.talks, g2.talks...) {
			if strings.Contains(tk, "go east") || strings.Contains(tk, "sail east") {
				t.Errorf("caster %v: early hop talk %s", caster, tk)
			}
		}
	}
}

// Act 3 portal: Mephisto is dead but the hero stands in town (a chores trip after the kill). The portal step is not
// ready there and nothing else walks back; record what the plan does so a change is a decision.
func TestAct3HopKilledButInTown(t *testing.T) {
	g := newHop(false, 3, true)
	g.W.Killed[task.BossMephisto] = true
	ex := task.NewExecutor(g, g)
	plan := fixedPlanner{task.Plan{ID: "quest." + task.QAct3Done, Group: task.QAct3Done, Nodes: task.Handler(task.QAct3Done)}}
	r, err := ex.Tick(context.Background(), plan)
	if err != nil || r.StepID != "" || g.W.Act != 3 {
		t.Fatalf("outcome %v step %q act %d err %v (U finding: the hop idles, see docs/probes/act-hop-review-2026-12-10.md)", r.Outcome, r.StepID, g.W.Act, err)
	}
}
