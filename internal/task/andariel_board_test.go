package task_test

import (
	"testing"

	"d2lod-bot/internal/task"
)

// The unattended hold is the guard of the board-off campaign: with the quest board on (World.BoardSM) the board's readiness and the
// act gate data decide, so the same world no longer reads as held (card bossquest, user decision 2026-12-02). Two merc states.
func TestAndarielHoldDoesNotApplyWithTheBoardOn(t *testing.T) {
	g, _ := task.GateFor(task.QAndariel)
	for _, merc := range []string{"alive", "none"} {
		held := floorWorld(20, merc, func(w *task.World) { w.AndarielHold = true })
		if why := g.NotReady(held); why == "" {
			t.Errorf("%s: the board-off hold must still refuse", merc)
		}
		w := floorWorld(20, merc, func(w *task.World) { w.AndarielHold = true; w.BoardSM = true })
		if why := g.NotReady(w); why != "" {
			t.Errorf("%s: with the board on the hold must not refuse: %s", merc, why)
		}
	}
}
