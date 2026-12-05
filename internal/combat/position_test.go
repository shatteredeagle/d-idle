package combat

import (
	"testing"

	"d2lod-bot/internal/input"
)

// awaydensity: with two retreat cells at the same distance from the nearest threat the emptier one wins; with a wall behind
// and the mover refusing every cell the answer is none (never a point the mover cannot reach).
func TestAwayPointPrefersEmptierCell(t *testing.T) {
	me := input.Point{X: 100, Y: 100}
	// a scattered ring (found by search): the angle-only rule walks to a cell with two threats within the radius, the density rule to an empty one
	threats := []input.Point{{X: 111, Y: 97}, {X: 107, Y: 103}, {X: 96, Y: 92}, {X: 89, Y: 104}, {X: 105, Y: 99}, {X: 105, Y: 109}}
	got, ok := awayPoint(me, threats, nil, 10, nil)
	if !ok {
		t.Fatal("no retreat in the open")
	}
	if crowdDensity(got, threats) > 0 {
		t.Fatalf("picked %v inside the pack (density %v)", got, crowdDensity(got, threats))
	}
}

func TestAwayPointWallBehindEightAdjacent(t *testing.T) {
	me := input.Point{X: 100, Y: 100}
	var ring []input.Point
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx != 0 || dy != 0 {
				ring = append(ring, input.Point{X: me.X + dx, Y: me.Y + dy})
			}
		}
	}
	if _, ok := awayPoint(me, ring, nil, 10, func(input.Point) bool { return false }); ok {
		t.Fatal("a cell was offered although none is reachable")
	}
	// reachable only far to the east: still a cell, and it is reachable
	valid := func(p input.Point) bool { return p.X >= me.X+5 }
	if got, ok := awayPoint(me, ring, nil, 10, valid); ok && !valid(got) {
		t.Fatalf("unreachable cell %v returned", got)
	}
}
