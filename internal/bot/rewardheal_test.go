package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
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

// paidTown flips the held quest to Done while the chores run: the game pays the reward on the first contact with the NPC.
type paidTown struct {
	*planRecTown
	q *fakeQuests
}

func (t *paidTown) Chores(ctx context.Context, p ChorePlan) (ChoreReport, error) {
	rep, err := t.planRecTown.Chores(ctx, p)
	if p.Heal {
		t.q.set(task.QCain, task.QuestState{Stage: task.StageDone, Ev: task.EvMemory})
	}
	return rep, err
}

// Owner decision 2026-12-07: a reward paid in passing at a town service is said once in the feed; no line when none was
// paid; the player's hand-in tap path stays unchanged (the held set is empty then, so nothing is emitted).
func TestRewardPaidInPassingEmitsOneEvent(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, pending := range []bool{true, false} {
			g := newRig(t)
			q := &fakeQuests{}
			tw := &paidTown{planRecTown: &planRecTown{fakeTown: g.town}, q: q}
			g.r.d.Town = tw
			g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true}
			if pending {
				q.set(task.QCain, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
			}
			g.w.set(func(w *world) { w.class, w.area, w.life, w.maxL = class, 1, 64, 100 })
			snap, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = snap
			g.r.obMu.Unlock()
			if _, err := g.r.townChores(context.Background(), ChorePlan{Reason: "heal", Heal: true}); err != nil {
				t.Fatal(err)
			}
			var evs []goals.Event
			for drained := false; !drained; {
				select {
				case ev := <-g.r.Events():
					if ev.Type == goals.EvRewardPaid {
						evs = append(evs, ev)
					}
				default:
					drained = true
				}
			}
			n := len(evs)
			want := 0
			if pending {
				want = 1
			}
			if n != want {
				t.Fatalf("%v pending=%v: %d reward events, want %d", class, pending, n, want)
			}
			if pending {
				if ev := evs[0]; ev.Quest != task.QCain || ev.Message == "" {
					t.Fatalf("%v: event %+v lacks the quest or the NPC name", class, ev)
				}
			}
		}
	}
}
