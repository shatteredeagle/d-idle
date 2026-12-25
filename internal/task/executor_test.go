package task

import (
	"context"
	"errors"
	"testing"
)

// Card giveupfix: a gate refusal that reaches the executor as a plain danger error is a hold, never a strike; a plain
// danger still parks after the strikes. Two builds.
func TestGateRefusalDangerIsNoStrike(t *testing.T) {
	cases := []struct {
		why  string
		hold bool
	}{
		{"refused (too_weak): area not allowed now: Cellar Level 1 (21): skipped (route, not a death)", true},
		{"not ready (potions): early road", true},
		{"quest.sisters_to_slaughter/to-catacombs: not ready: route guard (no town portal)", true},
		{"too weak for the Cellar", false},
		{"died on the way to the Cellar", false},
	}
	for _, class := range []string{"Druid", "Paladin"} {
		for _, c := range cases {
			w := World{Level: 8, Caster: class == "Druid"}
			step := Step{ID: "quest.x/go", Title: "Go to the Cellar", Need: func(World) (bool, Evidence) { return true, EvMemory },
				Do: func(context.Context, Actions) error { return Wrap(KindDanger, errors.New(c.why)) }}
			ex := NewExecutor(holdEnv{w}, nil)
			pl := holdPlanner{Plan{ID: "quest.x", Group: "x", Nodes: []Node{{Step: step}}}}
			for i := 0; i < 6; i++ {
				ex.Tick(context.Background(), pl)
			}
			_, blocked := ex.Blocked("x")
			if blocked == c.hold || (c.hold && ex.strikes["x"] != nil) {
				t.Errorf("%s %q: blocked=%v strikes=%v, hold want %v", class, c.why, blocked, ex.strikes["x"], c.hold)
			}
		}
	}
}
