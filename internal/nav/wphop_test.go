package nav

import (
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// hopSim: the town (1), Cold Plains (3, has a waypoint) and Stony Field (4, none) side by side; a waypoint stands in
// the town. wpWorks false models a character that never touched the Cold Plains waypoint (the row click does nothing).
func hopSim(wpWorks bool) (*sim, *Navigator, *[]int) {
	g := openField(1000, 1000, 300, 100)
	l1 := &simLevel{no: 1, rect: d2map.Rect{X: 1000, Y: 1000, W: 100, H: 100}}
	l3 := &simLevel{no: 3, rect: d2map.Rect{X: 1100, Y: 1000, W: 100, H: 100}}
	l4 := &simLevel{no: 4, rect: d2map.Rect{X: 1200, Y: 1000, W: 100, H: 100}}
	s := newSim(g, input.Point{X: 1020, Y: 1050}, l1, l3, l4)
	s.objects = nil
	s.units = nil
	s.objects = append(s.objects, d2Unit(11, 119, 1060, 1050))
	s.onInteract = func(s *sim, t input.Target) error { s.ui[0x14] = 1; return nil }
	var rows []int
	s.onClick = func(s *sim, x, y int) {
		if y == wpPanel.RowY[1] { // row 1 = Cold Plains
			rows = append(rows, 3)
			if wpWorks {
				s.px, s.py = 1150.5, 1050.5
				s.ui[0x14] = 0
			}
		}
	}
	return s, s.navigator(), &rows
}

// Level 4 has no waypoint of its own. The way back from the town (no portal after a save-and-exit chicken) takes the
// waypoint of the route level nearest to it instead of walking the whole chain; a waypoint that was never touched
// leaves the walk to the caller.
func TestToAreaHopsViaNearestRouteWaypoint(t *testing.T) {
	s, n, rows := hopSim(true)
	n.learn(1, 3) // the sim has no Blood Moor: the walk edge 1->3 stands in for the chain
	if no, err := n.waypointHop(ctxT(t), 1, 4); err != nil || no != 3 {
		t.Fatalf("hop: level %d err %v, want level 3", no, err)
	}
	if len(*rows) != 1 || s.cur().no != 3 {
		t.Fatalf("rows %v, in level %d", *rows, s.cur().no)
	}
}

func TestWaypointHopUntouchedFallsBack(t *testing.T) {
	s, n, rows := hopSim(false)
	if no, err := n.waypointHop(ctxT(t), 1, 4); err != nil || no != 0 {
		t.Fatalf("hop: level %d err %v, want no hop and no error", no, err)
	}
	if len(*rows) == 0 || s.cur().no != 1 {
		t.Fatalf("rows %v, in level %d", *rows, s.cur().no)
	}
}

func TestWaypointHopNothingToSave(t *testing.T) {
	_, n, rows := hopSim(true)
	if no, err := n.waypointHop(ctxT(t), 1, 2); err != nil || no != 0 || len(*rows) != 0 {
		t.Fatalf("a neighbour must be walked: level %d err %v rows %v", no, err, *rows)
	}
}
