package nav

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// monkGateNook is the Monastery Gate (level 26) around the door to the Outer Cloister, x 110..179, y 63..89, as the bot
// logged it ("nav: grid around the gate door", Sorceress seed 2711 and Paladin seed 2601, lab 2026-12-06/07; the same
// rows in both runs). The door (class 27) stands at (140,78); the south rows touch the Tamoe Highland (y 90 on).
var monkGateNook = []string{
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############.......##..................##.......#####################",
	"#############....................................#####################",
	"#############.......##..................##.......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####................####......#####################",
	"#############......####....#######.....####......#####################",
	"#############......####...#########....####......#####################",
	"######################################################################",
	"##############################..######################################",
	"#############################....#####################################",
	"###########################.........##################################",
	"####...............#####................####...............#######....",
	".##.......####.......##..................##.............#############.",
	".........######..........#...............#.............###############",
	".........######.........###.............###............##############.",
	".........#####...........#...............#..............############..",
	".........####............................................##########...",
	"..........##.....................................................#....",
}

// From the south nook beside the Tamoe Highland the door at (140,78) must be reached and used (card monkgatenav). The
// door cell is blocked and its snapped goal tied with a cell behind the door; the walk to the door ended in the nook,
// "could not reach the gate door ... closest reachable point {154 85}", and the travel failed with "no exit to that
// level: level 27 from 26" on every earned run. Must fail without the approach cell in useDoorAt.
func TestExitToOpensTheMonasteryGateDoorFromTheNook(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			g := asciiTruth(110, 63, monkGateNook...)
			g.SetBlock(d2map.Rect{X: 110, Y: 90, W: 70, H: 30}, make([]uint16, 70*30)) // the Tamoe Highland
			g.SetBlock(d2map.Rect{X: 110, Y: 33, W: 70, H: 30}, make([]uint16, 70*30)) // the Outer Cloister side
			door := d2map.Rect{X: 136, Y: 77, W: 9, H: 3}                              // the door's footprint (U: modelled)
			l26 := &simLevel{no: 26, rect: d2map.Rect{X: 110, Y: 63, W: 70, H: 27}}
			l7 := &simLevel{no: 7, rect: d2map.Rect{X: 110, Y: 90, W: 70, H: 30}}
			l27 := &simLevel{no: 27, rect: d2map.Rect{X: 110, Y: 33, W: 70, H: 30}}
			s := newSim(g, input.Point{X: 162, Y: 83}, l26, l7, l27)
			s.reveal = 300
			s.objects = append(s.objects, d2Unit(77, 27, 140, 78))
			l26.lm.Presets = []d2map.Preset{{Kind: d2map.PresetObject, ID: 27, Pos: d2map.Point{X: 140, Y: 78}}}
			s.revealRooms()
			opened := 0
			s.onInteract = func(s *sim, tg input.Target) error {
				if tg.ID == 77 && s.pos().Y < 86 && s.pos().X < 150 {
					opened++
					openDoor(s, door)
				}
				return nil
			}
			n := s.navigator()
			n.doorFn = func(class int) bool { return class == 27 }
			n.exploreFn = func(_ context.Context, _ func() bool, _ *input.Point) error { return ErrExplored }
			if err := n.ExitTo(ctxT(t), 27); err != nil {
				t.Fatalf("%s: exit: %v (at %v)", cls, err, s.pos())
			}
			if opened != 1 || s.cur().no != 27 {
				t.Fatalf("%s: door used %d times, level %d at %v", cls, opened, s.cur().no, s.pos())
			}
		})
	}
}

// A fight that cancels the walk to the gate door is no reach failure (card gatedoorlog): Sorceress seed 2710 logged
// "could not reach the gate door" 21 times, every one "context canceled" or "left the game to survive", and spent the
// once-per-game grid on the town. The interrupted walk logs as such and keeps the grid for a real failure.
func TestGateDoorWalkCancelledByAFightIsNoReachFailure(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			g := asciiTruth(110, 63, monkGateNook...)
			g.SetBlock(d2map.Rect{X: 110, Y: 90, W: 70, H: 30}, make([]uint16, 70*30))
			g.SetBlock(d2map.Rect{X: 110, Y: 33, W: 70, H: 30}, make([]uint16, 70*30))
			l26 := &simLevel{no: 26, rect: d2map.Rect{X: 110, Y: 63, W: 70, H: 27}}
			l7 := &simLevel{no: 7, rect: d2map.Rect{X: 110, Y: 90, W: 70, H: 30}}
			l27 := &simLevel{no: 27, rect: d2map.Rect{X: 110, Y: 33, W: 70, H: 30}}
			s := newSim(g, input.Point{X: 162, Y: 83}, l26, l7, l27)
			s.reveal = 300
			s.objects = append(s.objects, d2Unit(77, 27, 140, 78))
			l26.lm.Presets = []d2map.Preset{{Kind: d2map.PresetObject, ID: 27, Pos: d2map.Point{X: 140, Y: 78}}}
			s.revealRooms()
			ctx, cancel := context.WithCancel(ctxT(t))
			defer cancel()
			steps := 0
			s.onStep = func(*sim) {
				if steps++; steps == 3 { // the fight preempts the walk (safety decision crowd-retreat in the run)
					cancel()
				}
			}
			n := s.navigator()
			var buf bytes.Buffer
			n.log = slog.New(slog.NewTextHandler(&buf, nil))
			n.doorFn = func(class int) bool { return class == 27 }
			n.exploreFn = func(_ context.Context, _ func() bool, _ *input.Point) error { return ErrExplored }
			if err := n.ExitTo(ctx, 27); err == nil {
				t.Fatalf("%s: exit succeeded under a cancelled context", cls)
			}
			out := buf.String()
			if !strings.Contains(out, "gate door walk interrupted") {
				t.Fatalf("%s: no interrupted line in\n%s", cls, out)
			}
			if strings.Contains(out, "could not reach the gate door") || strings.Contains(out, "grid around the gate door") {
				t.Fatalf("%s: a cancelled walk logged as a reach failure:\n%s", cls, out)
			}
			if n.doorMapLogged {
				t.Fatalf("%s: the once-per-game grid was spent on a cancelled walk", cls)
			}
		})
	}
}
