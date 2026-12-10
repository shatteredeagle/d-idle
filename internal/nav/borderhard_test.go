package nav

import (
	"math"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

func stripSim(start input.Point) *sim {
	g := openField(3000, 3000, 200, 80)
	l1 := &simLevel{no: 1, rect: d2map.Rect{X: 3000, Y: 3000, W: 200, H: 60}}
	l3 := &simLevel{no: 3, rect: d2map.Rect{X: 3000, Y: 3060, W: 200, H: 20}}
	s := newSim(g, start, l1, l3)
	s.reveal = 300
	s.revealRooms()
	return s
}

// A walk whose goal lies ON the seam of a neighbour it does not want stops short of the seam: the planner never puts a
// cell of the path on the strip (card navbot, review 2026-12-04 H3). The soft cost only priced it, and the goal's own
// surroundings were free of it, so the path ended on the strip and the engine's click took the hero over (V live, the
// Monastery Gate walk: "left level 26 for 27 but ended in 7"). Two classes: the geometry is the same, the card is about
// the planner.
func TestPlanStopsShortOfAnUnwantedSeam(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			s := stripSim(input.Point{X: 3010, Y: 3050})
			n := s.navigator()
			n.wantExit = 5 // not level 3
			strip := s.cur().lm.BorderCells(3)
			if len(strip) == 0 {
				t.Fatal("the sim has no strip toward level 3")
			}
			goal := strip[len(strip)/2]
			wps, err := n.PathTo(input.Point{X: goal.X, Y: goal.Y})
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range wps {
				for _, c := range strip {
					if d := math.Hypot(float64(w.X-c.X), float64(w.Y-c.Y)); d <= borderHardR {
						t.Fatalf("waypoint %v is on the unwanted seam (%.1f from %v): %v", w, d, c, wps)
					}
				}
			}
		})
	}
}

// The wanted neighbour's strip stays open: the walk to the exit toward it ends on the seam.
func TestPlanReachesTheWantedSeam(t *testing.T) {
	s := stripSim(input.Point{X: 3010, Y: 3050})
	n := s.navigator()
	n.wantExit = 3
	strip := s.cur().lm.BorderCells(3)
	goal := strip[len(strip)/2]
	wps, err := n.PathTo(input.Point{X: goal.X, Y: goal.Y})
	if err != nil {
		t.Fatal(err)
	}
	if last := wps[len(wps)-1]; math.Hypot(float64(last.X-goal.X), float64(last.Y-goal.Y)) > 2 {
		t.Fatalf("the walk to the wanted seam ends at %v, goal %v", last, goal)
	}
}

// When the hard cells cut the only way (a corridor whose floor IS the seam) the soft plan is used.
func TestPlanFallsBackToTheSoftCostWhenTheSeamIsTheOnlyWay(t *testing.T) {
	g := openField(3000, 3000, 200, 80)
	blockRect(g, d2map.Rect{X: 3000, Y: 3000, W: 200, H: 58}) // only rows 3058, 3059 stay open: the seam row is the corridor
	l1 := &simLevel{no: 1, rect: d2map.Rect{X: 3000, Y: 3000, W: 200, H: 60}}
	l3 := &simLevel{no: 3, rect: d2map.Rect{X: 3000, Y: 3060, W: 200, H: 20}}
	s := newSim(g, input.Point{X: 3010, Y: 3058}, l1, l3)
	s.reveal = 300
	s.revealRooms()
	n := s.navigator()
	n.wantExit = 5
	if _, err := n.PathTo(input.Point{X: 3190, Y: 3058}); err != nil {
		t.Fatalf("the only way is along the seam: %v", err)
	}
}
