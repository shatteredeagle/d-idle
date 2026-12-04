package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
)

// Owner decision 2026-11-28: a player-owned quest's reward waits for the player. The held NPC is read from the quest
// row (claim "player"), never from a class or quest literal in the bot.
func TestRewardHeldFromTheRow(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress, d2.Barbarian} {
		g := newRig(t)
		q := &fakeQuests{}
		g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true}
		snap := func() *d2.Snapshot {
			s, _ := g.w.snapshot()
			s.Player.Class = class
			return s
		}
		if h := g.r.rewardHeld(snap()); len(h) != 0 {
			t.Fatalf("%v: nothing cleared, held %v", class, h)
		}
		q.set(task.QDen, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
		if h := g.r.rewardHeld(snap()); len(h) != 0 {
			t.Fatalf("%v: the Den row is claimed by the bot, held %v", class, h)
		}
		q.set(task.QCain, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
		h := g.r.rewardHeld(snap())
		if len(h[148]) != 1 || h[148][0] != task.QCain {
			t.Fatalf("%v: held %v, want Akara (148) for %s", class, h, task.QCain)
		}
		if why, held := g.r.rewardLeftToPlayer(148); held && why == "" {
			t.Fatal("empty reason")
		}
	}
}

// The legacy claim list never talks to the NPC of a player-claimed reward.
func TestClaimStepSkipsAPlayerReward(t *testing.T) {
	g := newRig(t)
	g.r.d.Quester = fakeQuester{w: g.w}
	g.r.loop.questPending = map[string]bool{task.QCain: true}
	snap, _ := g.w.snapshot()
	if g.r.claimStep(t.Context(), snap, control{}) {
		t.Fatal("claimStep acted")
	}
	if n := g.w.count("claim"); n != 0 || len(g.r.loop.questPending) != 0 {
		t.Fatalf("claims %d, pending %v", n, g.r.loop.questPending)
	}
}

// The rows follow the board: every quest the board never starts by itself (autoStart never) names a player claim on its
// reward step, and no quest the board may run does.
func TestPlayerClaimRowsMatchBoardAutoStart(t *testing.T) {
	b, err := questboard.Load()
	if err != nil {
		t.Fatal(err)
	}
	execStep("", "")
	for _, q := range b.Quests() {
		_, player := execPlayerNPC[q.ID]
		if player && q.AutoStart != "never" {
			t.Errorf("%s: claim player on a quest the board may run (autoStart %q)", q.ID, q.AutoStart)
		}
	}
	for _, id := range []string{task.QCain, "seven_tombs"} {
		if _, ok := execPlayerNPC[id]; !ok {
			t.Errorf("%s: no claim player row", id)
		}
	}
}

// The player's own hand-in tap is the claim: while it is served the hold is lifted (town and executor), then it returns.
// Two classes (the hold is data, not class code).
func TestHandInLiftsTheHold(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		q := &fakeQuests{}
		g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true}
		q.set(task.QCain, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
		s, _ := g.w.snapshot()
		s.Player.Class = class
		if len(g.r.rewardHeld(s)[148]) != 1 {
			t.Fatalf("%v: not held before", class)
		}
		g.r.playerHandIn.Store(true)
		if h := g.r.rewardHeld(s); len(h) != 0 {
			t.Fatalf("%v: held during the player's tap: %v", class, h)
		}
		if _, held := g.r.rewardLeftToPlayer(148); held {
			t.Fatalf("%v: executor refuses the player's tap", class)
		}
		g.r.playerHandIn.Store(false)
		if len(g.r.rewardHeld(s)[148]) != 1 {
			t.Fatalf("%v: hold did not return", class)
		}
	}
}

func TestRewardOfQuestHeld(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		q := &fakeQuests{}
		g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true}
		s, _ := g.w.snapshot()
		s.Player.Class = class
		if g.r.rewardOfQuestHeld(s, task.QCain) {
			t.Fatalf("%v: held before the quest is cleared", class)
		}
		q.set(task.QCain, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
		if !g.r.rewardOfQuestHeld(s, task.QCain) || g.r.rewardOfQuestHeld(s, task.QDen) {
			t.Fatalf("%v: wrong held set", class)
		}
	}
}
