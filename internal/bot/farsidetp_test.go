package bot

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/nav"
)

var farSideClasses = []d2.Class{d2.Sorceress, d2.Paladin}

// The walk out of area 5 toward 4 hits a shut door of the neighbour (Cathedral to the Inner Cloister in seed 2710): the
// travel leaves by town portal at once and walks on from town instead of failing the step.
func TestTravelFarSideDoorTakesTownPortal(t *testing.T) {
	for _, class := range farSideClasses {
		g := wpRig(t, map[int]bool{}, 5)
		g.w.set(func(w *world) { w.class = class })
		g.mover.exitErr = fmt.Errorf("%w: level 4 from 5", nav.ErrFarSideDoor)
		g.mover.exitErrIn = 5
		if err := g.r.travelTo(context.Background(), 3); err != nil {
			t.Fatalf("%v: %v (calls %v)", class, err, g.w.log())
		}
		if g.w.count("totown") != 1 || g.w.count("exit 4") != 1 || g.w.count("exit 3") != 1 {
			t.Fatalf("%v: calls %v", class, g.w.log())
		}
	}
}

// A portal that fails, or a second shut door on the same travel, returns the leg fault as before (no loop).
func TestTravelFarSideDoorPortalFails(t *testing.T) {
	for _, class := range farSideClasses {
		g := wpRig(t, map[int]bool{}, 5)
		g.w.set(func(w *world) { w.class = class })
		g.mover.exitErr = fmt.Errorf("%w: level 4 from 5", nav.ErrFarSideDoor)
		g.town.toTownErr = errors.New("no scroll and no walk")
		err := g.r.travelTo(context.Background(), 3)
		var leg *legFault
		if !errors.As(err, &leg) || !errors.Is(err, nav.ErrFarSideDoor) || g.w.count("totown") != 1 {
			t.Fatalf("%v: err %v, calls %v", class, err, g.w.log())
		}
	}
}

// Any other exit failure keeps the old path: no town portal from travelTo.
func TestTravelOtherExitErrorNoPortal(t *testing.T) {
	g := wpRig(t, map[int]bool{}, 5)
	g.mover.exitErr = fmt.Errorf("%w: level 4 from 5", nav.ErrNoExit)
	if err := g.r.travelTo(context.Background(), 3); err == nil || g.w.count("totown") != 0 {
		t.Fatalf("err %v, calls %v", err, g.w.log())
	}
}
