package nav

import (
	"context"
	"errors"
	"testing"
	"time"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// Cathedral back to the Inner Cloister (card navfarside, review 2026-12-04 section 10, 6 of 36 sweep seeds): the walk
// link between them is a Door object owned by the Inner Cloister. From the Cathedral side it is shut and not in any list
// of this level, so the edge reads closed along its whole width although d2d lists the neighbour as linked. The bot lingered
// 75 s at the wall, failed five times and left by portal. With the neighbour linked and every cell across closed the
// call fails at once with door_far_side. Both classes (the geometry knows none).
func TestExitToReportsTheFarSideDoorWithoutLingering(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			g := openField(3000, 3000, 200, 100)
			blockRect(g, d2map.Rect{X: 3000, Y: 3058, W: 200, H: 4}) // the wall with the neighbour's door in it
			l1 := &simLevel{no: 1, rect: d2map.Rect{X: 3000, Y: 3000, W: 200, H: 60}}
			l2 := &simLevel{no: 2, rect: d2map.Rect{X: 3000, Y: 3060, W: 200, H: 40}}
			s := newSim(g, input.Point{X: 3100, Y: 3050}, l1, l2)
			s.reveal = 300
			s.revealRooms()
			l := s.levels[0]
			adj := l.lm.Adjacent
			if len(adj) == 0 {
				t.Skip("the sim builds no adjacency for this layout")
			}
			rect := adj[0].Rect
			strip := d2map.Rect{X: 3000, Y: 3056, W: 200, H: 1}
			apply := func(*sim) {
				l.lm.Adjacent, l.lm.Pending = nil, 1
				l.lm.Unproven = []d2map.Adjacent{{LevelNo: 2, Rect: rect, Contact: strip}}
				l.lm.ClosedAcross = map[int]bool{2: true}
			}
			apply(s)
			s.onStep = apply
			n := s.navigator()
			n.exploreFn = func(context.Context, func() bool, *input.Point) error { return ErrExplored }
			t0 := s.Now()
			err := n.ExitTo(ctxT(t), 2)
			if !errors.Is(err, ErrFarSideDoor) || !errors.Is(err, ErrNoExit) {
				t.Fatalf("error %v, want door_far_side wrapping no exit", err)
			}
			if d := s.Now().Sub(t0); d >= borderLinger {
				t.Fatalf("the call took %v of game time, the linger is %v", d, borderLinger)
			}
		})
	}
}

func TestFarSideNeedsTheLinkAndTheWait(t *testing.T) {
	lm := &d2map.LevelMap{ClosedAcross: map[int]bool{32: true}}
	if farSideShut(lm, 32, farSideLinger-time.Second) {
		t.Fatal("reported before the wait")
	}
	if !farSideShut(lm, 32, farSideLinger) {
		t.Fatal("not reported after the wait")
	}
	if farSideShut(lm, 28, time.Hour) || farSideShut(nil, 32, time.Hour) {
		t.Fatal("reported for a level that is not marked closed")
	}
}

// With the engine's own "debug doors" naming a shut door of the neighbour against this level (LevelMap.FarSideDoor, card
// doorsverb) the far-side verdict needs no wait; without it the 12 s remain, and the door alone (no closed edge) is no proof.
func TestFarSideDoorFromTheVerbNeedsNoWait(t *testing.T) {
	lm := &d2map.LevelMap{ClosedAcross: map[int]bool{32: true}, FarSideDoor: map[int]bool{32: true}}
	if !farSideShut(lm, 32, 0) {
		t.Fatal("a door the engine names did not end the wait")
	}
	if farSideShut(lm, 28, 0) {
		t.Fatal("reported for a level the engine named nothing for")
	}
	lm.ClosedAcross = nil
	if farSideShut(lm, 32, time.Hour) {
		t.Fatal("a named door without a closed edge counted: the gap may be open (the door is elsewhere)")
	}
	lm = &d2map.LevelMap{ClosedAcross: map[int]bool{32: true}}
	if farSideShut(lm, 32, 0) || !farSideShut(lm, 32, farSideLinger) {
		t.Fatal("the fallback wait changed")
	}
}

// No usable gate and the engine names a shut door of the neighbour against this level: the call ends at once with
// door_far_side, with no linger and no exploring (the contact the bot proved was a stray cell next to the door).
func TestExitToFarSideDoorFromTheVerbWithoutAGate(t *testing.T) {
	g := openField(3000, 3000, 200, 100)
	blockRect(g, d2map.Rect{X: 3000, Y: 3058, W: 200, H: 4})
	l1 := &simLevel{no: 1, rect: d2map.Rect{X: 3000, Y: 3000, W: 200, H: 60}}
	l2 := &simLevel{no: 2, rect: d2map.Rect{X: 3000, Y: 3060, W: 200, H: 40}}
	s := newSim(g, input.Point{X: 3100, Y: 3050}, l1, l2)
	s.reveal = 300
	s.revealRooms()
	l := s.levels[0]
	apply := func(*sim) {
		l.lm.Adjacent, l.lm.Unproven, l.lm.Pending = nil, nil, 0
		l.lm.FarSideDoor = map[int]bool{2: true}
	}
	apply(s)
	s.onStep = apply
	n := s.navigator()
	explored := false
	n.exploreFn = func(context.Context, func() bool, *input.Point) error { explored = true; return ErrExplored }
	t0 := s.Now()
	err := n.ExitTo(ctxT(t), 2)
	if !errors.Is(err, ErrFarSideDoor) || !errors.Is(err, ErrNoExit) {
		t.Fatalf("error %v, want door_far_side wrapping no exit", err)
	}
	if explored || s.Now().Sub(t0) > 5*time.Second {
		t.Fatalf("explored %v, took %v of game time", explored, s.Now().Sub(t0))
	}
	// without the engine's word the old path stands: no gate, explore, no exit
	l.lm.FarSideDoor = nil
	s.onStep = func(*sim) { l.lm.Adjacent, l.lm.Unproven, l.lm.Pending = nil, nil, 0 }
	n2 := s.navigator()
	n2.exploreFn = func(context.Context, func() bool, *input.Point) error { return ErrExplored }
	if err := n2.ExitTo(ctxT(t), 2); errors.Is(err, ErrFarSideDoor) || !errors.Is(err, ErrNoExit) {
		t.Fatalf("without the verb: %v", err)
	}
}
