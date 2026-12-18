package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// A hand-over the fighter refuses (a fight already runs inside a fight) ends at once and is not called again within the
// hold; after the hold it tries once more. Run for a Sorceress and a Paladin snapshot (the rule reads no class).
func TestPackYieldRefusalIsBounded(t *testing.T) {
	hostile := []d2.Unit{{ID: 99}, {ID: 5}}
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		d, calls := yieldFixture(false, combat.ErrNestedRefused)
		d.Snapshot = func() (*d2.Snapshot, error) {
			return &d2.Snapshot{Player: &d2.Player{Area: 2, Class: class}, Monsters: []d2.Unit{{ID: 5}}}, nil
		}
		clock := time.Unix(1000, 0)
		d.Now = func() time.Time { return clock }
		y := PackYield(d)
		for i := 0; i < 50; i++ {
			if err := y(context.Background(), hostile); err != nil {
				t.Fatalf("%v: refusal must end the hand-over without an error, got %v", class, err)
			}
		}
		if *calls != 1 {
			t.Fatalf("%v: %d Clear calls inside the hold, want 1", class, *calls)
		}
		clock = clock.Add(yieldRefusedHold + time.Millisecond)
		_ = y(context.Background(), hostile)
		if *calls != 2 {
			t.Fatalf("%v: %d Clear calls after the hold, want 2", class, *calls)
		}
	}
}
