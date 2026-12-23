package bot

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/questboard"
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

// Card andyhold: the readiness of the Andariel chunk names the closed road on its walk, for a caster and a melee hero.
func TestBoardReadinessNamesAClosedRoad(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, closed := range []bool{true, false} {
			t.Run(fmt.Sprintf("%v/closed=%v", class, closed), func(t *testing.T) {
				g, _, _ := smBoardRig(t, class, func(tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
				lvl, life := 40, 1400
				if closed {
					lvl, life = 5, 40
				}
				g.w.set(func(w *world) { w.level, w.maxL, w.life = lvl, life, life })
				g.mover.routeFn = func(from, to int) ([]int, error) {
					if !closed {
						return nil, fmt.Errorf("no route") // nothing to guard: no reason
					}
					return []int{10, to}, nil
				}
				g.r.SetQuestMargin(func(s *d2.Snapshot, boss, diff string, potions int) (questboard.Hero, *questboard.Encounter, bool) {
					h := questboard.Hero{Class: class.String(), Level: s.Player.Level, MercHired: true, MercAlive: true, Potions: 8}
					if boss == "" {
						return h, nil, true
					}
					return h, &questboard.Encounter{Name: boss, Kind: "boss", Area: 37, Best: 3, Low: 2, Known: true}, true
				})
				g.run()
				defer g.finish()
				g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
				q, c := sistersAndariel(t, g.r)
				rd, _ := g.r.QuestReadiness(q, c)
				found := false
				for _, r := range rd.Reasons {
					found = found || r.Code == "route_closed"
				}
				if found != closed {
					t.Fatalf("route_closed reason = %v, want %v: %+v", found, closed, rd)
				}
			})
		}
	}
}
