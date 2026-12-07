package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
)

// heldHealTown is a town whose healer holds a quest reward for the player (town.HealHeld).
type heldHealTown struct {
	Townsman
	held bool
}

func (t heldHealTown) HealHeld(int) bool { return t.held }

// Jobs 20261206-235208-415bd-0c750d and 20261207-001529-87ea4-d7b582 (Paladin arm A): back in town at life 64% with the
// Cain report waiting at Akara, the heal was held (Akara pays the player's reward on first contact) and the low life gate
// held every tick, so the player's Hand in tap was never served. Under the hold the gate serves the tap first.
func TestLowLifeGateServesTheHandInWhenTheHealIsHeld(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			g, x := boardRig(t, true)
			g.r.d.Town = heldHealTown{Townsman: g.r.d.Town, held: true}
			rt := g.r.qbRT()
			q, c := boardChunk(t, x, "den_of_evil", "clear_den")
			req := boardHandInReq{ctx: context.Background(), q: q, c: c, done: make(chan error, 1)}
			rt.reqs <- req
			low := &d2.Snapshot{Player: &d2.Player{Class: class, Area: 1, Life: 50, MaxLife: 100}}
			if !g.r.belowResume(low.Player) {
				t.Skip("50% is above the resume line of this tuning")
			}
			if !g.r.lowLifeGate(context.Background(), low, control{}) {
				t.Fatal("the gate did not act")
			}
			if len(rt.reqs) != 0 {
				t.Fatal("the hand-in tap stayed queued behind the low life gate")
			}
			select {
			case <-req.done:
			default:
				t.Fatal("the tap was taken but not answered")
			}
		})
	}
}
