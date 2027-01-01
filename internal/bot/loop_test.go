package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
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

// A crowd abandon skips the area and returns nowhere, except while a board boss script runs: then the arena is not
// banned and the trip returns to it (task crowdskipboss).
func TestCrowdAbandonBossRunKeepsArena(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, boss := range []bool{false, true} {
			g := newRig(t)
			g.w.set(func(w *world) { w.state = d2.StateInGame; w.area = 37; w.class = class; w.life, w.maxL = 60, 100 })
			g.w.belt()
			snap, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = snap
			g.r.obMu.Unlock()
			g.r.bossRun.Store(boss)
			g.r.handleSafety(context.Background(), SafetyCrowdAbandon)
			tr := g.r.loop.trip
			if tr == nil {
				t.Fatalf("class %v boss %v: no trip", class, boss)
			}
			skipped := g.r.avoidedNow()[37]
			if boss && (skipped || tr.returnTo != 37) {
				t.Fatalf("class %v: boss run: skipped=%v returnTo=%d, want no skip and 37", class, skipped, tr.returnTo)
			}
			if !boss && (!skipped || tr.returnTo != 0) {
				t.Fatalf("class %v: normal: skipped=%v returnTo=%d, want skip and 0", class, skipped, tr.returnTo)
			}
		}
	}
}

// The arena is kept by its target as well: the boss run already ended (bossRun false, E2 Sorceress 3603) but the board
// holds an unfinished boss chunk whose arena is the abandoned area. A non-boss area, and a chunk that is no longer
// live, still skip (card crowdskipboss2).
func TestCrowdAbandonBoardArenaKeepsArena(t *testing.T) {
	// bossArea is filled only for boss chunks (assess); the rig cannot accept the gated Andariel chunk at clvl 3, so a
	// chunk the rig accepts stands in: the helper reads the run status and bossArea by key, not the chunk's name.
	const quest, chunk = "den_of_evil", "clear_den"
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, c := range []struct {
			name     string
			area     int // where the crowd abandon fires
			cancel   bool
			wantKeep bool
			setArena bool
		}{
			{"boss chunk live, its arena", 37, false, true, true},
			{"boss chunk live, other area", 5, false, false, true},
			{"boss chunk closed, its arena", 37, true, false, true},
			{"no arena known", 37, false, false, false},
		} {
			t.Run(class.String()+"/"+c.name, func(t *testing.T) {
				g, x, _ := smBoardRig(t, class, nil)
				g.w.set(func(w *world) { w.state = d2.StateInGame; w.area = c.area; w.class = class; w.life, w.maxL = 60, 100 })
				g.w.belt()
				snap, _ := g.w.snapshot()
				g.r.obMu.Lock()
				g.r.ob.lastSnap = snap
				g.r.obMu.Unlock()
				if err := x.Accept(quest, chunk); err != nil {
					t.Fatal(err)
				}
				if c.cancel {
					if err := x.Cancel(quest, chunk); err != nil {
						t.Fatal(err)
					}
				}
				rt := g.r.qbRT()
				rt.mu.Lock()
				rt.bossArea = map[string]int{}
				if c.setArena {
					rt.bossArea[questboard.ChunkKey(quest, chunk)] = 37
				}
				rt.mu.Unlock()
				g.r.bossRun.Store(false)
				g.r.handleSafety(context.Background(), SafetyCrowdAbandon)
				tr := g.r.loop.trip
				if tr == nil {
					t.Fatal("no trip")
				}
				skipped := g.r.avoidedNow()[c.area]
				if c.wantKeep && (skipped || tr.returnTo != c.area) {
					t.Fatalf("skipped=%v returnTo=%d, want no skip and %d", skipped, tr.returnTo, c.area)
				}
				if !c.wantKeep && (!skipped || tr.returnTo != 0) {
					t.Fatalf("skipped=%v returnTo=%d, want skip and 0", skipped, tr.returnTo)
				}
			})
		}
	}
}
