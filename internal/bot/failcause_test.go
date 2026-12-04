package bot

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/nav"
)

// reworded carries a nav error under a text of its own: the retry policy must follow the typed cause, not the words
// (card navbot: Runner.fail used to match the error TEXT "nav: no exit to that level").
type reworded struct{ err error }

func (e reworded) Error() string { return "the way out of the level is closed" }
func (e reworded) Unwrap() error { return e.err }

func TestFailCauseFollowsTheTypeNotTheText(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want failCause
	}{
		{"sentinel", nav.ErrNoExit, causeNoExit},
		{"wrapped", fmt.Errorf("exit to Barracks: %w: level 28 from 27", nav.ErrNoExit), causeNoExit},
		{"reworded", reworded{fmt.Errorf("x: %w", nav.ErrNoExit)}, causeNoExit},
		{"joined", errors.Join(errors.New("a"), nav.ErrNoExit), causeNoExit},
		{"same words, no sentinel", errors.New("nav: no exit to that level"), causeOther},
		{"blocked", fmt.Errorf("exit: %w", nav.ErrBlockedByObjects), causeBlocked},
		{"far side", fmt.Errorf("exit: %w", nav.ErrFarSideDoor), causeFarSide},
		{"no path", fmt.Errorf("walk: %w", nav.ErrNoPath), causeNoPath},
		{"other", errors.New("something else"), causeOther},
		{"nil", nil, causeNone},
	}
	for _, c := range cases {
		if got := causeOf(c.err); got != c.want {
			t.Errorf("%s: cause %v, want %v", c.name, got, c.want)
		}
	}
}

func TestNoExitCoolDownIsTyped(t *testing.T) {
	for _, cl := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.class = cl
		g.r.poll()
		cool := time.Duration(g.r.e.Tune.Bot.NoExitCoolSec) * time.Second
		t0 := g.r.e.Clock.Now()
		g.r.fail(context.Background(), control{}, "travel to Cathedral", reworded{fmt.Errorf("x: %w", nav.ErrNoExit)})
		if d := g.r.e.Clock.Now().Sub(t0); d < cool {
			t.Fatalf("class %v: a typed no-exit with other words waited %v, want at least %v", cl, d, cool)
		}
		g.r.loop.failures = 0
		t0 = g.r.e.Clock.Now()
		g.r.fail(context.Background(), control{}, "travel to Cathedral", errors.New("exit: nav: no exit to that level"))
		if d := g.r.e.Clock.Now().Sub(t0); d >= cool {
			t.Fatalf("class %v: the same words without the sentinel waited %v", cl, d)
		}
	}
}
