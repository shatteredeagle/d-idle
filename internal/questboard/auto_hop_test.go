package questboard

import (
	"testing"
	"time"
)

// The act 3 hop (autoStart firstKill, owner exception 2026-12-10): the board takes the red portal by itself after the
// first Mephisto kill, never while the hero farms him, never once the hero is in Act 4.

const hop = "act3_done"

// doneBefore marks every quest of Acts 1 and 2 done so that no act boss quest competes with the hop.
func doneBefore(a *autoRig) {
	for _, q := range a.b.Quests() {
		if q.Act < 3 {
			a.f.DoneQuest[q.ID] = TierSave
		}
	}
}

func TestActHopFirstKill(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 45)
			a.f.DoneQuest["guardian"] = TierSave
			doneBefore(a)
			a.c.add(time.Hour)
			if act := a.tickAuto(AutoInput{Calm: true, Farming: true}); act.Quest == hop {
				t.Fatalf("farming must not hop: %+v", act)
			}
			a = newReadyRig(t, bd.class, 45)
			a.f.DoneQuest["guardian"] = TierSave
			doneBefore(a)
			a.c.add(time.Hour)
			if act := a.tickAuto(AutoInput{Calm: true}); act.Kind != AutoStarted || act.Quest != hop {
				t.Fatalf("first kill must hop: %+v", act)
			}
		})
	}
}

func TestActHopNotBeforeKillOrAfterAct4(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 45)
			if act := a.tickAuto(AutoInput{Calm: true}); act.Quest == hop {
				t.Fatalf("no kill yet: %+v", act)
			}
			a.f.DoneQuest["guardian"] = TierSave
			a.f.DoneQuest[hop] = TierMemory // standing in Act 4
			if act := a.tickAuto(AutoInput{Calm: true}); act.Quest == hop {
				t.Fatalf("already in Act 4: %+v", act)
			}
		})
	}
}
