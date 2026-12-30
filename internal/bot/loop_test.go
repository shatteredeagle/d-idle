package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// slowWatchClock registers its watcher late (real time, as a goroutine that loses the race would) and records the
// virtual time at registration and whether the action had already slept by then.
type slowWatchClock struct {
	*watchClock
	regAt     time.Time
	slept     bool
	sleptSeen bool
}

func (c *slowWatchClock) Watch(every time.Duration, fn func()) func() {
	time.Sleep(20 * time.Millisecond)
	c.mu.Lock()
	c.regAt, c.sleptSeen = c.vclock.Now(), c.slept
	c.mu.Unlock()
	return c.watchClock.Watch(every, fn)
}

func (c *slowWatchClock) Sleep(d time.Duration) {
	c.mu.Lock()
	c.slept = true
	c.mu.Unlock()
	c.watchClock.Sleep(d)
}

// The guard registers on the acting goroutine before the action's first step, so its baseline and poll ticks do not
// depend on goroutine scheduling (task guardreg).
func TestGuardRegistersBeforeTheActionRuns(t *testing.T) {
	g := newRig(t)
	sc := &slowWatchClock{watchClock: &watchClock{vclock: g.clock}}
	g.e.Clock, g.r.e.Clock = sc, sc
	g.w.set(func(w *world) { w.state = d2.StateInGame; w.area = 2; w.life, w.maxL = 40, 40 })
	g.r.gen = 1
	start := g.clock.Now()
	every := time.Duration(g.r.e.Tune.Bot.WatchMs) * time.Millisecond
	act := func(ctx context.Context) error {
		for i := 0; i < 3; i++ {
			sc.Sleep(every)
		}
		return nil
	}
	g.r.runAction(context.Background(), 1, StateClearing, "test", 0, act)
	if sc.sleptSeen || !sc.regAt.Equal(start) {
		t.Fatalf("registered at %v (start %v), action had run: %v", sc.regAt, start, sc.sleptSeen)
	}
	if sc.calls != 3 {
		t.Fatalf("guard fired %d times, want 3 (one per chunk)", sc.calls)
	}
}

func TestCrowdAbandonLine(t *testing.T) {
	ok := combat.PortalCast{Started: true, OK: true}
	bad := combat.PortalCast{Started: true, OK: false}
	cases := []struct {
		name string
		pc   *combat.PortalCast
		want string
	}{
		{"no diag", nil, "cast a portal"},
		{"cast ok", &ok, "cast a portal"},
		{"cast failed", &bad, "portal cast failed"},
		{"never started", &combat.PortalCast{}, "cast a portal"},
	}
	for _, c := range cases {
		if got := crowdAbandonLine(c.pc); !strings.Contains(got, c.want) || strings.Contains(got, "opened a portal") {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}
