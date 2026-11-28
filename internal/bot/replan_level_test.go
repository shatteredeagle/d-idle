package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// A level-up while the target comes from a path that bypasses the plan step (poverty farm, gold order) re-plans once:
// the next target call is the re-plan, after it the guard has no level reason left. Lab 2026-11-28: the guard cancelled
// the clearing action every tick (thousands of lines per class run) until poverty mode ended.
func TestLevelUpOutsideThePlanStepReplansOnce(t *testing.T) {
	paths := map[string]func(g *rig, order func()){
		"poverty":    func(g *rig, _ func()) { g.r.loop.broke.on = true },
		"gold order": func(_ *rig, order func()) { order() },
	}
	for _, cl := range []d2.Class{d2.Druid, d2.Barbarian} {
		for name, enter := range paths {
			g, c := farmRig(t, 9, cl)
			g.r.spec = levelGoalControl().spec
			g.r.ob.stepLevel = 9 // the plan step last chose at clvl 9
			enter(g, func() { c.Start() })
			g.w.set(func(w *world) { w.level = 10 })
			g.r.poll()
			if why := g.r.replanCause(g.r.latest(), StateClearing); why != "character level changed" {
				t.Fatalf("%v %s: the level-up itself must re-plan, got %q", cl, name, why)
			}
			a, ok := g.r.target(g.r.latest(), levelGoalControl())
			if !ok {
				t.Fatalf("%v %s: no target after the level-up", cl, name)
			}
			if g.r.loop.stepArea != 0 {
				t.Fatalf("%v %s: the plan step chose the target, the test does not cover the bypass", cl, name)
			}
			g.w.set(func(w *world) { w.area = a })
			g.r.poll()
			for i := 0; i < 3; i++ {
				if why := g.r.replanCause(g.r.latest(), StateClearing); why != "" {
					t.Fatalf("%v %s: guard tick %d after the re-plan cancels again: %s", cl, name, i, why)
				}
			}
		}
	}
}
