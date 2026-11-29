package nav

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/input"
)

// A log kept at info shows one "nav teleport" line for the first hop that moved in a level, not one per hop.
func TestTeleportFirstHopPerLevelLogsAtInfo(t *testing.T) {
	g := wallMaze()
	s := newSim(g, input.Point{X: 2090, Y: 2100})
	n := s.navigator()
	var buf bytes.Buffer
	n.log = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	n.TeleportKey = "f2"
	tuningOf(n).Nav.ExploreTimeoutSec = 2000
	done := func() bool { return s.pos().X > 2115 }
	if err := n.ExploreToward(ctxT(t), input.Point{X: 2290, Y: 2100}, done); err != nil {
		t.Fatal(err)
	}
	if len(s.casts) == 0 {
		t.Fatal("no teleport casts")
	}
	if got := strings.Count(buf.String(), `msg="nav teleport" `); got != 1 {
		t.Fatalf("%d info hop lines over %d casts, want 1:\n%s", got, len(s.casts), buf.String())
	}
	if !strings.Contains(buf.String(), "level=") {
		t.Fatalf("hop line without level: %s", buf.String())
	}
	// the first hop in another level logs at info again
	n.teleInfoLevel++
	o, err := n.observeWait(ctxT(t))
	if err != nil {
		t.Fatal(err)
	}
	if moved, _, err := n.hopAt(ctxT(t), o, input.Point{X: o.pos.X + 15, Y: o.pos.Y}); err != nil || !moved {
		t.Fatalf("hop: moved %v err %v", moved, err)
	}
	if got := strings.Count(buf.String(), `msg="nav teleport" `); got != 2 {
		t.Fatalf("%d info hop lines after a level change, want 2", got)
	}
}
