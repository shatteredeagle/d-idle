package d2dtown

import (
	"testing"
	"time"

	"d2lod-bot/internal/input"
)

type waitIn struct {
	input.Controller
	waited []time.Duration
}

func (w *waitIn) Wait(d time.Duration)                                 { w.waited = append(w.waited, d) }
func (w *waitIn) MoveMouse(x, y int) error                             { return nil }
func (w *waitIn) Click(b input.Button, x, y int, m ...input.Mod) error { return nil }

func TestHoverFirstWaitsOnTheControllerClock(t *testing.T) {
	// A wall sleep would cost the full 470 ms on every try; the fastest of several tries is immune to a loaded host
	// stalling one of them (the recorded waits below are the exact assertion).
	var w *waitIn
	best := time.Hour
	for i := 0; i < 5; i++ {
		w = &waitIn{}
		start := time.Now()
		if err := HoverFirst(w).Click(input.Left, 10, 10); err != nil {
			t.Fatal(err)
		}
		best = min(best, time.Since(start))
	}
	if best > 400*time.Millisecond {
		t.Fatalf("slept wall time although the controller has a clock: fastest of 5 tries %v", best)
	}
	if len(w.waited) != 2 || w.waited[0] != 120*time.Millisecond || w.waited[1] != 350*time.Millisecond {
		t.Fatalf("waited %v", w.waited)
	}
}
