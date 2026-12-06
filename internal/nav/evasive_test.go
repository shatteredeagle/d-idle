package nav

import (
	"context"
	"testing"

	"d2lod-bot/internal/input"
)

// An evasive walk never takes the town portal escape; an ordinary one does (card evademask).
func TestWalkEscapeMaskedWhenEvasive(t *testing.T) {
	for _, evasive := range []bool{false, true} {
		s := newSim(openField(1000, 1000, 100, 60), input.Point{X: 1010, Y: 1030})
		n := s.navigator()
		calls := 0
		n.Escape = func(ctx context.Context) error { calls++; return nil }
		ctx := context.Background()
		if evasive {
			ctx = input.WithEvasive(ctx)
		}
		_ = n.walkEscape(ctx, &obs{pos: input.Point{X: 1010, Y: 1030}}, &walkState{})
		if (calls == 1) == evasive {
			t.Fatalf("evasive=%v: escape calls %d", evasive, calls)
		}
	}
}
