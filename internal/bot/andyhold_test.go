package bot

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/task"
)

type holdEnvW struct{ w task.World }

func (h holdEnvW) World(context.Context) (task.World, error) { return h.w, nil }

type holdPlanW struct{ p task.Plan }

func (h holdPlanW) Plan(task.World, task.Session) task.Plan { return h.p }

// Card andyhold: the walk-time hop guard refuses a closed road inside the step; the executor must hold (no strike, no
// park) for a closed road and keep its three strikes for a kit refusal. Two classes.
func TestClosedRoadRefusalHoldsNotParks(t *testing.T) {
	cases := []struct {
		name, why string
		held      bool
	}{
		{"road life floor", "Underground Passage Level 1 (10): route guard (life 100 needed for the underground_passage road (max life 86))", true},
		{"road level floor", "Underground Passage Level 1 (10): route guard (level 8 needed for the underground_passage road (clvl 5))", true},
		{"kit shortage keeps its path", "Outer Cloister (27): route guard (1 healing potions < 2)", false},
	}
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range cases {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {})
			g.w.set(func(w *world) { w.class = class })
			acts := taskActs{r: g.r}
			refusal := g.r.refuse(fmt.Errorf("%w: %s", errAreaGated, tc.why))
			step := task.Step{ID: "quest.sisters_to_slaughter/to-catacombs", Title: "Go to Catacombs level 4",
				Need: func(task.World) (bool, task.Evidence) { return true, task.EvMemory },
				Do:   func(context.Context, task.Actions) error { return acts.tag(refusal) }}
			ex := task.NewExecutor(holdEnvW{task.World{Level: 8}}, nil)
			pl := holdPlanW{task.Plan{ID: "quest.sisters_to_slaughter", Group: "sisters_to_slaughter", Nodes: []task.Node{{Step: step}}}}
			var last task.Result
			for i := 0; i < 6; i++ {
				last, _ = ex.Tick(context.Background(), pl)
			}
			_, blocked := ex.Blocked("sisters_to_slaughter")
			if tc.held && (blocked || last.Outcome != task.OutRetry || !last.Hold || last.Code != "route_closed") {
				t.Errorf("%v %s: want a hold, got blocked=%v %+v", class, tc.name, blocked, last)
			}
			if !tc.held && !blocked {
				t.Errorf("%v %s: want the old strikes and a park, got %+v", class, tc.name, last)
			}
			if tc.held && !strings.Contains(whyOf(last), "route guard") {
				t.Errorf("%v %s: the hold lost its words: %q", class, tc.name, whyOf(last))
			}
		}
	}
}
