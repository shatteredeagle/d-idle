package task

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// Card giveupfix2: a kit-only guard refusal whose chores trip cannot fix it ("not ready: route guard (no town portal)",
// Earned arm SXBT6715, 43 parks) is a hold, never one of the three tries. Two builds (Caster differs only).
func TestKitOnlyGuardRefusalIsAHold(t *testing.T) {
	area := Area(routeFirstArea)
	for _, class := range []string{"Druid", "Paladin"} {
		for _, tc := range []struct{ name, why string }{
			{"no town portal", "no town portal"},
			{"mana", "0 mana potions < 2 (caster)"},
		} {
			caster := class == "Druid"
			if tc.name == "mana" && !caster {
				continue
			}
			w := World{Level: 20, Gold: 50, Potions: 6, ManaPotions: 0, Caster: caster, InTown: true, Area: 1, BoardSM: true, RouteBlocked: tc.why}
			f0 := fieldReady(area)(w)
			if f0 == nil || !strings.Contains(f0.Why, "not ready: route guard ("+tc.why+")") {
				t.Fatalf("%s %s: guard fault %+v", class, tc.name, f0)
			}
			for _, chores := range []string{"errors", "ranStillShort"} {
				step := Step{ID: "quest.sisters_to_slaughter/to-catacombs", Title: "Go", Ready: fieldReady(area),
					Need: func(World) (bool, Evidence) { return true, EvMemory }, Do: func(context.Context, Actions) error { return nil }}
				ex := NewExecutor(holdEnv{w}, choresActs{fail: chores == "errors"})
				pl := holdPlanner{Plan{ID: "quest.x", Group: "x", Nodes: []Node{{Step: step}}}}
				for i := 0; i < 12; i++ {
					r, _ := ex.Tick(context.Background(), pl)
					if r.Outcome == OutBlocked {
						t.Fatalf("%s %s/%s tick %d: escaped %+v", class, tc.name, chores, i, r)
					}
				}
				if _, blocked := ex.Blocked("x"); blocked || ex.strikes["x"] != nil || ex.fails[step.ID] != 0 {
					t.Errorf("%s %s/%s: blocked=%v strikes=%v fails=%v", class, tc.name, chores, blocked, ex.strikes["x"], ex.fails)
				}
			}
		}
	}
}

type choresActs struct {
	Actions
	fail bool
}

func (c choresActs) Chores(context.Context) error {
	if c.fail {
		return errors.New("no town portal available")
	}
	return nil
}
