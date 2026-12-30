package combat

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"

	"context"
	"d2lod-bot/internal/input"
	"testing"

	"d2lod-bot/internal/d2"
)

// A runner (monstats Run column, data) in the pack holds the melee back-off; the same pack of walkers still backs off.
// Two builds: the default Paladin and the Blizzard Paladin.
func TestMeleeGuardHoldsAgainstRunners(t *testing.T) {
	for _, build := range []Build{"", BuildBlizzard} {
		for _, run := range []int{0, 3} {
			h, g := newHandGame(t)
			cat := palCatalog()
			m := *cat.Monsters[clsFallen]
			m.Run = run
			cat.Monsters[clsFallen] = &m
			h.f.SetCatalog(cat)
			g.p.LeftSkill = 106
			g.aura = 102
			h.s.life = 50
			for i := 0; i < 5; i++ {
				h.s.addMon(uint32(10+i), clsFallen, 101+float64(i%3), 101+float64(i/3), 400, 0, 0)
			}
			snap, _ := g.snap()
			moved, err := h.f.meleeGuard(context.Background(), snap, ProfileFor(d2.Paladin, build).Melee, newFightState())
			if err != nil || moved != (run == 0) {
				t.Errorf("build %q run %d: moved=%v err=%v", build, run, moved, err)
			}
		}
	}
}

// failMover returns a fixed GoTo error. The harness fighters use the test catalog (palCatalog and the sim), not the
// shipped class data; move() reads no class data, so the two Paladin builds only prove the log does not depend on one.
type failMover struct {
	Mover
	err error
}

func (m failMover) GoTo(ctx context.Context, p input.Point) error { return m.err }

func TestMoveLogsContextCause(t *testing.T) {
	errSlice := errors.New("boss slice ended")
	for _, build := range []Build{"", BuildBlizzard} {
		t.Run("build "+string(build), func(t *testing.T) {
			h, _ := newHandGame(t)
			var buf bytes.Buffer
			h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
			h.f.Build = build
			target := input.Point{X: 1010, Y: 1020}

			// cut: the cause reaches the log and the error is returned unchanged
			ctx, cancel := context.WithCancelCause(context.Background())
			cancel(errSlice)
			h.f.mv = failMover{h.f.mv, context.Canceled}
			if err := h.f.move(ctx, target); !errors.Is(err, context.Canceled) {
				t.Fatalf("cut move returned %v", err)
			}
			out := buf.String()
			if !strings.Contains(out, "move cut") || !strings.Contains(out, "boss slice ended") || strings.Contains(out, "move failed") {
				t.Errorf("cut move log: %s", out)
			}

			// not cut: still "move failed", no cause line
			buf.Reset()
			h.f.mv = failMover{h.f.mv, errors.New("nav: no path")}
			_ = h.f.move(context.Background(), target)
			out = buf.String()
			if !strings.Contains(out, "move failed") || strings.Contains(out, "move cut") {
				t.Errorf("failed move log: %s", out)
			}
		})
	}
}
