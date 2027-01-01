package task

import (
	"context"
	"strings"
	"testing"
)

// Card guardrestock: an optional step (the Charsi greeting) that ran clean and left its Need true is skipped once, and
// its line is not the "ran but is still needed" failure wording (town.plan.guard-blocked-restock asserts none of those).
// A required step keeps the failure wording. Two builds.
func TestOptionalCleanRunSkipLineIsNotAFailure(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		w := World{Level: 22, Caster: class == "Sorceress"}
		mk := func(opt bool) Result {
			step := Step{ID: "quest.tools_of_the_trade/talk-charsi", Title: "Talk to Charsi", Optional: opt,
				Need: func(World) (bool, Evidence) { return true, EvMemory },
				Do:   func(context.Context, Actions) error { return nil }}
			ex := NewExecutor(holdEnv{w}, nil)
			pl := holdPlanner{Plan{ID: "quest.tools_of_the_trade", Group: "tools_of_the_trade", Nodes: []Node{{Step: step}}}}
			r, _ := ex.Tick(context.Background(), pl)
			return r
		}
		r := mk(true)
		if r.Outcome != OutSkipped || r.Err == nil || strings.Contains(r.Err.Error(), "ran but is still needed") {
			t.Errorf("%s optional: outcome %v err %v, want skipped without the failure wording", class, r.Outcome, r.Err)
		}
		r = mk(false)
		if r.Err == nil || !strings.Contains(r.Err.Error(), "ran but is still needed") {
			t.Errorf("%s required: err %v, want the failure wording", class, r.Err)
		}
	}
}
