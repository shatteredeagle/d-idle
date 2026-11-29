package nav

import (
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// nav.fullGrid (card knownedge): a level grid that is measured whole is planned on alone; a partial one keeps the
// optimistic walk and the reveal path. Both starts are the Tower Cellar 5 walk of the Paladin and the Sorceress
// (cellar5Starts: the nav has no class data, they differ in where the walk starts).

func wholeNav(t *testing.T, start input.Point) *Navigator {
	t.Helper()
	_, n := newKnown(t, openField(20, 20, 200, 120), start, true)
	return n
}

// partialNav: the same level, but only the ground near the hero is known (like a level whose rooms are not up).
func partialNav(t *testing.T, start input.Point) *Navigator {
	t.Helper()
	s := newSim(openField(20, 20, 200, 120), start)
	s.Update()
	n := s.navigator()
	n.w = knownSim{s}
	return n
}

func TestFullyKnownIsMeasuredWithFullGrid(t *testing.T) {
	for _, c := range cellar5Starts {
		if !wholeNav(t, c.start).fullyKnown() {
			t.Errorf("%s: a whole grid is not fully known with nav.fullGrid", c.class)
		}
		if partialNav(t, c.start).fullyKnown() {
			t.Errorf("%s: a partial grid counts as fully known with nav.fullGrid (the world source's blanket true was trusted)", c.class)
		}
	}
}

// A goal beyond a whole grid is projected onto the nearest cell of the grid and the plan is partial (the closest
// reachable point), never an error: the Countess locate asked for a preset far outside the level (V lab 2026-11-28).
// Two levels (different rectangles), goals west, north-east and far away in world units.
func TestGoalOutsideWholeGridIsClamped(t *testing.T) {
	levels := []struct {
		name        string
		x, y, w, h  int
		start, goal input.Point
		endX, endY  int // the nearest cell of the rectangle to the goal
	}{
		{"west", 20, 20, 200, 120, input.Point{X: 100, Y: 70}, input.Point{X: 5, Y: 70}, 20, 70},
		{"far", 400, 300, 150, 90, input.Point{X: 450, Y: 340}, input.Point{X: 12578, Y: 11043}, 549, 389},
	}
	for _, l := range levels {
		_, n := newKnown(t, openField(l.x, l.y, l.w, l.h), l.start, true)
		o, err := n.observe()
		if err != nil {
			t.Fatal(err)
		}
		res, err := n.plan(o.lm, l.start, l.goal, 3, nil, 0)
		if err != nil {
			t.Fatalf("%s: err = %v, want a path to the closest point", l.name, err)
		}
		if !res.partial || len(res.wps) == 0 {
			t.Fatalf("%s: partial %v waypoints %d, want a partial path", l.name, res.partial, len(res.wps))
		}
		end := res.wps[len(res.wps)-1]
		if abs(end.X-l.endX) > 3 || abs(end.Y-l.endY) > 3 {
			t.Errorf("%s: path ends at %v, want near (%d,%d)", l.name, end, l.endX, l.endY)
		}
	}
}

// With a partial grid the optimistic walk toward the unknown goal stays (nothing known leads there yet).
func TestPartialGridStillWalksOptimistically(t *testing.T) {
	goal := input.Point{X: 200, Y: 120}
	for _, c := range cellar5Starts {
		n := partialNav(t, c.start)
		o, err := n.observe()
		if err != nil {
			t.Fatal(err)
		}
		if gridWhole(o.lm) {
			t.Fatalf("%s: test geometry: the grid must be partial", c.class)
		}
		res, err := n.plan(o.lm, c.start, goal, 3, nil, 0)
		if err != nil || !res.optimistic {
			t.Errorf("%s: plan %v optimistic %v, want an optimistic path", c.class, err, res.optimistic)
		}
	}
}

func TestGridWholeNeedsEveryCell(t *testing.T) {
	g := openField(20, 20, 10, 10)
	lm := &d2map.LevelMap{Rect: d2map.Rect{X: 20, Y: 20, W: 10, H: 10}, Grid: g}
	if !gridWhole(lm) {
		t.Fatal("a fully known rectangle is whole")
	}
	lm.Rect.W = 11
	if gridWhole(lm) {
		t.Fatal("a rectangle larger than the known cells is not whole")
	}
	if gridWhole(nil) || gridWhole(&d2map.LevelMap{}) {
		t.Fatal("no map is not whole")
	}
}
