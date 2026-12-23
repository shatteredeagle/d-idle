package task

import (
	"context"
	"errors"
	"testing"
)

// Card andyhold: a refusal from inside a step that is tagged Hold is no strike; an untagged danger fault keeps the
// three strikes and parks the group.
func TestHeldDangerIsNoStrike(t *testing.T) {
	refusal := errors.New("area not allowed now: Underground Passage Level 1 (10): route guard (life 100 needed)")
	for _, class := range []string{"Sorceress", "Paladin"} {
		for _, held := range []bool{true, false} {
			err := Wrap(KindDanger, refusal)
			if held {
				err = Hold("route_closed", err)
			}
			w := World{Level: 8, Caster: class == "Sorceress"}
			step := Step{ID: "quest.x/go", Title: "Go to Catacombs level 4", Need: func(World) (bool, Evidence) { return true, EvMemory },
				Do: func(context.Context, Actions) error { return err }}
			ex := NewExecutor(holdEnv{w}, nil)
			pl := holdPlanner{Plan{ID: "quest.x", Group: "x", Nodes: []Node{{Step: step}}}}
			var last Result
			for i := 0; i < 6; i++ {
				last, _ = ex.Tick(context.Background(), pl)
			}
			why, blocked := ex.Blocked("x")
			if held {
				if blocked || last.Outcome != OutRetry || !last.Hold || last.Code != "route_closed" || ex.strikes["x"] != nil {
					t.Errorf("%s held: blocked=%v (%s) result %+v strikes %v", class, blocked, why, last, ex.strikes["x"])
				}
			} else if !blocked || last.Outcome != OutBlocked {
				t.Errorf("%s plain danger must still park after the strikes: %+v", class, last)
			}
		}
	}
}
