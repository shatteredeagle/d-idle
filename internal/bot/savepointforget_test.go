package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// A Save and Exit relaunch is a new game: the loop's cleared set must not survive it. On a backend with no menu poll
// (d2d, the fakeCycler here) the observer's newGames never moves, so syncGames cannot forget and noTarget used to start a
// second, extra game right after the save point.
func TestSavePointForgetsClearedAreas(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			g, c := spRig(t)
			g.w.set(func(w *world) { w.class = class })
			g.r.loop.cleared = map[int]bool{2: true, 3: true}
			g.clock.Sleep(25 * time.Minute)
			g.w.set(func(w *world) { w.exp = 5000 })
			if !g.r.savePointStep(context.Background(), spSnap(g), c) {
				t.Fatal("no save point")
			}
			if g.w.count("newgame") != 1 {
				t.Fatalf("log: %s", g.w.log())
			}
			if n := len(g.r.loop.cleared); n != 0 {
				t.Fatalf("cleared set kept %d areas after the save point: noTarget would start a second game", n)
			}
		})
	}
}

// A failed save point (no new game came of it) and the in-place save keep the cleared set: the game is the same one.
func TestSavePointKeepsClearedWhenNoNewGame(t *testing.T) {
	g, c := spRig(t)
	g.r.loop.cleared = map[int]bool{2: true}
	g.r.d.Cycler = failCycler{}
	g.clock.Sleep(25 * time.Minute)
	g.w.set(func(w *world) { w.exp = 5000 })
	g.r.savePointStep(context.Background(), spSnap(g), c)
	if len(g.r.loop.cleared) != 1 {
		t.Fatal("a failed save point must not forget the game")
	}
}
