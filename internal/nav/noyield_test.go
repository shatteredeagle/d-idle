package nav

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Card nestfight: a walk marked input.WithNoYield (the crowd retreat step) never calls the Yield hook; it ends with ErrStuck
// at the first stuck check. The same walk without the mark yields (TestPackStallYieldsToCombat).
func TestBoundedWalkNeverYields(t *testing.T) {
	s := newSim(packCorridor(), input.Point{X: 1010, Y: 1030})
	s.units, s.solidUnits = packUnits(), true
	n := s.navigator()
	n.Yield = func(ctx context.Context, near []d2.Unit) error {
		t.Error("a bounded walk yielded into a fight")
		return nil
	}
	err := n.GoTo(input.WithNoYield(ctxT(t)), input.Point{X: 1150, Y: 1030})
	if !errors.Is(err, ErrStuck) {
		t.Fatalf("bounded walk through a solid pack = %v, want ErrStuck", err)
	}
}
