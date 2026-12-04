package nav

import (
	"math"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

const borderHardRTest = 2.0 // the hard core of the strip: the production radius is borderHardR

// A walk to a goal beside the border strip of another level never plans a cell within borderHardRTest of that strip: the
// engine's own pather executes the click toward a waypoint and slides over the seam (V live, Monastery Gate to the
// Outer Cloister: "left level 26 for 27 but ended in 7"). The goal lies 3 subtiles from the strip, inside the 6 subtile
// zone where the soft cost used to be switched off.
func TestPlanKeepsOutOfTheHardBorderCells(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			g := openField(3000, 3000, 200, 80)
			l1 := &simLevel{no: 1, rect: d2map.Rect{X: 3000, Y: 3000, W: 200, H: 60}}
			l3 := &simLevel{no: 3, rect: d2map.Rect{X: 3000, Y: 3060, W: 200, H: 20}}
			s := newSim(g, input.Point{X: 3010, Y: 3050}, l1, l3)
			s.reveal = 300
			s.revealRooms()
			n := s.navigator()
			n.wantExit = 5 // not level 3
			strip := s.cur().lm.BorderCells(3)
			if len(strip) == 0 {
				t.Fatal("the sim has no strip toward level 3")
			}
			goal := input.Point{X: 3190, Y: 3057}
			wps, err := n.PathTo(goal)
			if err != nil {
				t.Fatal(err)
			}
			prev := input.Point{X: 3010, Y: 3050}
			for _, w := range wps {
				for k := 0.0; k <= 1.0; k += 0.01 {
					p := input.Point{X: prev.X + int(k*float64(w.X-prev.X)), Y: prev.Y + int(k*float64(w.Y-prev.Y))}
					if math.Hypot(float64(p.X-goal.X), float64(p.Y-goal.Y)) < 3 {
						continue // the goal's own cell
					}
					for _, c := range strip {
						if d := math.Hypot(float64(p.X-c.X), float64(p.Y-c.Y)); d < borderHardRTest {
							t.Fatalf("the path passes %.1f from the unwanted strip cell %v at %v: %v", d, c, p, wps)
						}
					}
				}
				prev = w
			}
		})
	}
}
