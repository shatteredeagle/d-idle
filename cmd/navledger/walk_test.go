package main

import "testing"

func TestGridComponents(t *testing.T) {
	g := newGrid([]string{
		"..#..",
		"..#..",
		"###..",
		"..#..",
	})
	if g.comp(0, 0, 0) == 0 || g.comp(0, 0, 0) == g.comp(4, 0, 0) {
		t.Fatal("left and right halves are separate components")
	}
	if g.comp(3, 0, 0) != g.comp(4, 3, 0) {
		t.Fatal("right half is one component")
	}
	if g.comp(2, 0, 0) != 0 {
		t.Fatal("a wall cell has no component without a radius")
	}
	if g.comp(2, 0, 1) == 0 {
		t.Fatal("a radius snaps to the nearest open cell")
	}
}

func TestGridNoCornerCut(t *testing.T) {
	g := newGrid([]string{
		".#",
		"#.",
	})
	if g.comp(0, 0, 0) == g.comp(1, 1, 0) {
		t.Fatal("a diagonal between two walls must not connect")
	}
}

func TestDoorsOpenAWall(t *testing.T) {
	rows := []string{"..#..", "..#..", "..#.."}
	if newGrid(rows).comp(0, 1, 0) == newGrid(rows).comp(4, 1, 0) {
		t.Fatal("precondition: wall separates")
	}
	opened := withDoors(rows, []wdoor{{Kind: "door", X: 0.4, Y: 0.2}})
	g := newGrid(opened)
	if g.comp(0, 1, 0) != g.comp(4, 1, 0) {
		t.Fatalf("door at cell (0.4,0.2) = subtile (2,1) must open the wall: %v", opened)
	}
}

func TestTargetsClosedBorder(t *testing.T) {
	var rec wrec
	rec.L.HX, rec.L.HY = 10, 10
	rec.Edges = append(rec.Edges, struct {
		N, Side, Lo, Hi, Line int
		LinkedAt              string
		In, Out               []bool
	}{N: 5, Side: 3, Lo: 0, Hi: 6, Line: 99, LinkedAt: "x",
		In: []bool{false, false, false, false, false, false}, Out: []bool{true, true, true, true, true, true}})
	_, pts, closed := targets(&rec)
	if len(pts) != 0 || len(closed) != 1 {
		t.Fatalf("a border closed on the far side is not a walk target: %v %v", pts, closed)
	}
}
