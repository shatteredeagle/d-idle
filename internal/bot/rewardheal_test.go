package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// planRecTown records the plan of every chore run of the fake town.
type planRecTown struct {
	*fakeTown
	plans []ChorePlan
}

func (t *planRecTown) Chores(ctx context.Context, p ChorePlan) (ChoreReport, error) {
	t.plans = append(t.plans, p)
	return t.fakeTown.Chores(ctx, p)
}

// Owner decision 2026-12-07: a pending quest reward never blocks the heal or any service chore. Jobs
// 20261206-235208-415bd-0c750d and 20261207-001529-87ea4-d7b582: back in town at life 64% with the Cain report waiting at
// Akara, the heal was skipped and the low life gate held for 30 virtual minutes. Now the hero heals and refills, the
// reward stays the player's (the executor still refuses the claim talk), and a town with no reward pending is unchanged.
func TestPendingRewardNeverBlocksTheHeal(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, pending := range []bool{true, false} {
			g := newRig(t)
			tw := &planRecTown{fakeTown: g.town}
			g.r.d.Town = tw
			q := &fakeQuests{}
			g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true}
			if pending {
				q.set(task.QCain, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
			}
			g.w.set(func(w *world) { w.class, w.area, w.life, w.maxL = class, 1, 64, 100 })
			s, _ := g.w.snapshot()
			if !g.r.belowResume(s.Player) {
				t.Skip("64% is above the resume line of this tuning")
			}
			if !g.r.lowLifeGate(context.Background(), s, control{}) {
				t.Fatalf("%v pending=%v: the gate did not act", class, pending)
			}
			if len(tw.plans) == 0 || !tw.plans[0].Heal {
				t.Fatalf("%v pending=%v: no heal trip ran: %+v", class, pending, tw.plans)
			}
			after, _ := g.w.snapshot()
			if after.Player.Life != after.Player.MaxLife {
				t.Fatalf("%v pending=%v: life %d after the heal", class, pending, after.Player.Life)
			}
			if g.r.loop.healFails >= healFailLimit {
				t.Fatalf("%v pending=%v: the gate counts the heal as failed", class, pending)
			}
			held := len(g.r.rewardHeld(after)[148]) == 1
			if held != pending {
				t.Fatalf("%v pending=%v: reward held %v; the reward stays the player's only while it waits", class, pending, held)
			}
			if n := g.w.count("claim"); n != 0 {
				t.Fatalf("%v pending=%v: the bot claimed %d rewards", class, pending, n)
			}
		}
	}
}
