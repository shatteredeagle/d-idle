package points

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// A desk on a virtual clock (Config.Now and Sleep, what cmd/d2bot wires under lockstep) polls the read-back a fixed
// number of times whatever the wall speed, and takes no wall time. Two builds: the Sorceress and the Paladin of tables().
func TestReadBackPollCountIsVirtual(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			virtual := time.Unix(1000, 0)
			var polls int
			var slept time.Duration
			d := NewDesk(Config{
				Hero: "H", T: tables(),
				Now:   func() time.Time { return virtual },
				Sleep: func(_ context.Context, w time.Duration) error { virtual = virtual.Add(w); slept += w; return nil },
				Fresh: func(context.Context) (*d2.Player, error) { polls++; return &d2.Player{Class: class}, nil },
			})
			start := time.Now()
			if _, err := d.fresh(context.Background(), func(*d2.Player) bool { return false }); err != nil {
				t.Fatal(err)
			}
			if time.Since(start) > time.Second {
				t.Fatal("the read-back took wall time")
			}
			// 6 s window at 150 ms: the first read plus one per sleep up to the deadline
			if want := int(readBackWindow/(150*time.Millisecond)) + 1; polls != want {
				t.Fatalf("polls %d want %d", polls, want)
			}
			if slept != readBackWindow {
				t.Fatalf("slept %v", slept)
			}
		})
	}
}
