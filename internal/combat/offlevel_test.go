package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Hostiles drops a monster the level does not contain (card smithfix: the Barracks arrival listed Outer Cloister
// Devilkin beyond the exit; a walk toward one clamped to the exit and bounced the hero back). A Paladin-sized and a
// Sorceress-sized player (class independent: the rule only reads a point).
func TestHostilesSkipsMonstersOffTheLevel(t *testing.T) {
	for _, pl := range []struct {
		name string
		life int
	}{{"paladin", 250}, {"sorceress", 170}} {
		s := baseSnap()
		s.Player.Life, s.Player.MaxLife = pl.life, pl.life
		inside := mon(s.Player.ID+1, clsFallen, s.Player.X+10, s.Player.Y)
		beyond := mon(s.Player.ID+2, clsFallen, s.Player.X, s.Player.Y+25)
		s.Monsters = []d2.Unit{inside, beyond}
		off := func(x, y int) bool { return y > s.Player.Y+15 }
		if hs := Hostiles(s, HostileCtx{Cat: testCatalog(), ClassLvl: 20}); len(hs) != 2 {
			t.Fatalf("%s: without a level rule %d targets, want 2", pl.name, len(hs))
		}
		hs := Hostiles(s, HostileCtx{Cat: testCatalog(), ClassLvl: 20, OffLevel: off})
		if len(hs) != 1 || hs[0].Unit.ID != inside.ID {
			t.Errorf("%s: targets %v, want only the monster inside the level", pl.name, hs)
		}
	}
}

type offLevelMover struct{ Mover }

func (offLevelMover) OffLevel(p input.Point) bool { return p.Y > 120 }

// The fighter hands its mover's level rule to Hostiles; a mover without one leaves the context as it was.
func TestHostileCtxTakesTheMoversLevelRule(t *testing.T) {
	h := newHarness(t)
	h.f.mv = offLevelMover{}
	hc := h.f.hostileCtx(baseSnap().Player)
	if hc.OffLevel == nil || !hc.OffLevel(100, 130) || hc.OffLevel(100, 110) {
		t.Fatal("OffLevel not wired from the mover")
	}
	h.f.mv = nil
	if h.f.hostileCtx(baseSnap().Player).OffLevel != nil {
		t.Fatal("a fighter without a mover has a level rule")
	}
}
