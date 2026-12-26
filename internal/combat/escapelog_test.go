package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// escapetotal: the cumulative counter advances once per blocked decision (even when the log line is deduped) and not otherwise.
func TestEscapeBlockedTotalCountsEveryBlock(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		_, in := portalDecision(cls, 0, 200, guardTargets(3, guardMon(3), false))
		clk := &stepClock{t: time.Unix(1000, 0)}
		f := &Fighter{e: &env.Env{Clock: clk}}
		snap := &d2.Snapshot{}
		before := EscapeBlockedTotal()
		f.noteEscapeBlocked(in, DrinkLife, snap)
		f.noteEscapeBlocked(in, DrinkLife, snap) // inside escapeGap: no second log line, still counted
		if got := EscapeBlockedTotal() - before; got != 2 {
			t.Errorf("%v: blocked twice, counter advanced by %d", cls, got)
		}
		before = EscapeBlockedTotal()
		f.noteEscapeBlocked(in, TownPortal, snap) // the escape was taken
		in.InFight = false
		f.noteEscapeBlocked(in, DrinkLife, snap) // no fight
		if got := EscapeBlockedTotal() - before; got != 0 {
			t.Errorf("%v: not blocked, counter advanced by %d", cls, got)
		}
	}
}
