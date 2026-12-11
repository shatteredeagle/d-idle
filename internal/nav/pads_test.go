package nav

import (
	"math"
	"strconv"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// The Arcane Sanctuary is platforms over a void joined by teleport pads (V lab, pads.go). Three platforms in a row: pad P1
// on A leads to B, B has the pad it landed on (P1b, back to A) and P2 (to C); the goal is on C. Must fail without hopPad:
// GoTo ends in ErrNoPath on A. Two builds walk it (the hop is class-free).
func TestGoToHopsTeleportPadsToAnIslandGoal(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress", "presets-only"} {
		t.Run(cls, func(t *testing.T) {
			g := openField(1000, 1000, 600, 60)
			blockRect(g, d2map.Rect{X: 1100, Y: 1000, W: 100, H: 60}) // the void between A and B
			blockRect(g, d2map.Rect{X: 1300, Y: 1000, W: 100, H: 60}) // and between B and C
			l1 := &simLevel{no: 74, rect: d2map.Rect{X: 1000, Y: 1000, W: 600, H: 60}}
			s := newSim(g, input.Point{X: 1010, Y: 1030}, l1)
			s.reveal = 400
			p1, p1b, p2 := input.Point{X: 1060, Y: 1052}, input.Point{X: 1220, Y: 1052}, input.Point{X: 1280, Y: 1052}
			for i, p := range []input.Point{p1, p1b, p2} {
				if cls == "presets-only" { // far pads are known from the level map only
					l1.lm.Presets = append(l1.lm.Presets, d2map.Preset{Kind: d2map.PresetObject, ID: 192, Pos: d2map.Point{X: p.X, Y: p.Y}})
					continue
				}
				s.objects = append(s.objects, d2Unit(uint32(40+i), 192, p.X, p.Y))
			}
			dest := map[input.Point]input.Point{p1: {X: 1220, Y: 1049}, p1b: {X: 1060, Y: 1049}, p2: {X: 1450, Y: 1030}}
			armed := map[input.Point]bool{p1: true, p1b: true, p2: true}
			s.onStep = func(s *sim) {
				for p, to := range dest {
					d := math.Hypot(s.px-float64(p.X), s.py-float64(p.Y))
					if d > 6 {
						armed[p] = true
					} else if d < 2 && armed[p] {
						armed[p] = false
						armed[to] = false
						s.px, s.py = float64(to.X)+0.5, float64(to.Y)+0.5
						for q := range dest { // landing beside the pair stands on it, which fires nothing
							if math.Hypot(float64(q.X-to.X), float64(q.Y-to.Y)) < 6 {
								armed[q] = false
							}
						}
						return
					}
				}
			}
			n := s.navigator()
			goal := input.Point{X: 1500, Y: 1030}
			if err := n.GoTo(ctxT(t), goal); err != nil {
				t.Fatalf("goto: %v (at %v)", err, s.pos())
			}
			if dist(s.pos(), goal) > 6 {
				t.Fatalf("ended at %v", s.pos())
			}
		})
	}
}

// Without a pad the same void stays a no-path (the old behaviour).
func TestGoToWithoutPadsStillFails(t *testing.T) {
	g := openField(1000, 1000, 600, 60)
	blockRect(g, d2map.Rect{X: 1100, Y: 1000, W: 100, H: 60})
	l1 := &simLevel{no: 74, rect: d2map.Rect{X: 1000, Y: 1000, W: 600, H: 60}}
	s := newSim(g, input.Point{X: 1010, Y: 1030}, l1)
	s.reveal = 400
	if err := s.navigator().GoTo(ctxT(t), input.Point{X: 1500, Y: 1030}); err == nil {
		t.Fatal("reached an island without a pad")
	}
}

// A pad pair under padJump apart (375 of 800 pairs in game.exe's level 74, V run decomp66) with the hero starting within 12
// of the landing: the jump is read from the twin, not from the start of the hop. Every pad class hops, and a decoy pad of
// another class in the same area must not be taken for the twin.
func TestGoToHopsShortPairOfEveryPadClass(t *testing.T) {
	for _, cls := range teleportPadClasses {
		for _, build := range []string{"Paladin", "Sorceress"} { // the hop is class-free; both builds walk it
			t.Run(build+"/"+itoa(cls), func(t *testing.T) {
				g := openField(1000, 1000, 300, 60)
				blockRect(g, d2map.Rect{X: 1101, Y: 1000, W: 2, H: 60})
				l1 := &simLevel{no: 74, rect: d2map.Rect{X: 1000, Y: 1000, W: 300, H: 60}}
				s := newSim(g, input.Point{X: 1099, Y: 1045}, l1)
				s.reveal = 400
				p1, p2 := input.Point{X: 1098, Y: 1052}, input.Point{X: 1108, Y: 1052}
				s.objects = append(s.objects, d2Unit(40, cls, p1.X, p1.Y), d2Unit(41, cls, p2.X, p2.Y))
				blockRect(g, d2map.Rect{X: p1.X, Y: p1.Y, W: 1, H: 1}) // a pad cell reads blocked: the hop clicks it from beside
				blockRect(g, d2map.Rect{X: p2.X, Y: p2.Y, W: 1, H: 1})
				var to *input.Point // the operate fires on the step after the click, then the click's own walk is over
				s.onClickWorld = func(s *sim, w input.Point) {
					if d, ok := map[input.Point]input.Point{p1: p2, p2: p1}[w]; ok {
						to = &d
					}
				}
				s.onStep = func(s *sim) {
					if to != nil {
						s.px, s.py = float64(to.X)+0.5, float64(to.Y)-1.5 // beside the twin (V run: within 2 subtiles)
						s.target, to = nil, nil
					}
				}
				goal := input.Point{X: 1150, Y: 1030}
				if err := s.navigator().GoTo(ctxT(t), goal); err != nil {
					t.Fatalf("goto: %v (at %v)", err, s.pos())
				}
				if dist(s.pos(), goal) > 6 {
					t.Fatalf("ended at %v", s.pos())
				}
			})
		}
	}
}

func TestPadTwinIsSameClassSameRoom(t *testing.T) {
	all := []padRef{{input.Point{X: 0, Y: 0}, 192}, {input.Point{X: 20, Y: 0}, 304}, {input.Point{X: 40, Y: 10}, 192}, {input.Point{X: 500, Y: 0}, 192}}
	if tw, ok := padTwin(all, all[0]); !ok || tw != (input.Point{X: 40, Y: 10}) {
		t.Fatalf("twin %v %v", tw, ok)
	}
	if _, ok := padTwin(all, all[3]); ok {
		t.Fatal("a pad 460 away is not in the room")
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
