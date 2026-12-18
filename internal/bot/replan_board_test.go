package bot

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
)

// A level-up during a clearing action whose step the board holds (target() never runs, so it never refreshes
// stepLevel) cancels exactly once; the next guard looks stay quiet until the next level.
func TestLevelUpOnTheBoardPathReplansOnce(t *testing.T) {
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, _ := farmRig(t, 9, cl)
		g.r.spec = levelGoalControl().spec
		g.r.ob.stepLevel = 9
		count := func() (n int) {
			for i := 0; i < 4; i++ {
				g.r.guardOnce(context.Background(), func(e error) {
					if errors.Is(e, errReplan) {
						n++
					}
				}, StateClearing)
			}
			return n
		}
		if n := count(); n != 0 {
			t.Fatalf("%v: %d re-plans before any level-up", cl, n)
		}
		g.w.set(func(w *world) { w.level = 10 })
		if n := count(); n != 1 {
			t.Fatalf("%v: %d errReplan after one level-up, want 1", cl, n)
		}
		g.w.set(func(w *world) { w.level = 11 })
		if n := count(); n != 1 {
			t.Fatalf("%v: %d errReplan after the second level-up, want 1", cl, n)
		}
	}
}
