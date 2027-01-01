package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
)

// callIndex is the position of the first world call with the prefix (-1: none).
func callIndex(g *rig, prefix string) int {
	for i, c := range strings.Split(g.w.log(), " | ") {
		if strings.HasPrefix(c, prefix) {
			return i
		}
	}
	return -1
}

// Card corpseorder (finding F3): with a cycler and a corpse click, a death is answered by the reset first: no field corpse
// run, no chore before the pickup; the one chore round follows the pickup. Two classes.
func TestResetFirstOrderAfterDeath(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := newRig(t)
			tk := &fakeTaker{g: g}
			g.r.d.CorpseTake = tk
			g.r.d.Cycler = fakeCycler{g.w}
			g.mover.exploreFn = blockExplore
			g.w.set(func(w *world) {
				w.class, w.level, w.area = class, 3, 2
				w.x, w.y = 300, 310
				w.items = append(w.items, gearUnit())
			})
			g.run()
			defer g.finish()
			g.r.Start(farm("Blood Moor"))
			g.waitFor("in field", func() bool { return g.w.count("explore") > 0 })
			die(g)
			g.waitFor("death", func() bool { return len(g.events(goals.EvDeath)) == 1 })
			respawn(g)
			g.w.set(func(w *world) { w.x, w.y = 300, 310 })
			g.waitFor("corpse taken in town", func() bool { return tk.calls.Load() > 0 })
			g.waitFor("fresh game", func() bool { return g.w.count("newgame") > 0 })
			ng, take, chores := callIndex(g, "newgame"), callIndex(g, "takecorpse"), callIndex(g, "chores")
			if n := g.w.count("back 2"); n != 0 {
				t.Fatalf("%d field corpse tries: %s", n, g.w.log())
			}
			if chores >= 0 && chores < take {
				t.Fatalf("chores (call %d) ran before the pickup (call %d): %s", chores, take, g.w.log())
			}
			if ng > take {
				t.Fatalf("the reset (call %d) came after the pickup (call %d)", ng, take)
			}
		})
	}
}

// The pickup in reset-first order is followed by exactly one chore round; a pickup that finds nothing falls back to ONE poverty
// rebuild while the hero is short of gear, and a second call queues nothing.
func TestResetFirstFallbackOnce(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := newRig(t)
			g.w.set(func(w *world) { w.class = class })
			g.r.poll()
			g.r.corpseTown.set(g.clock.Now(), 0)
			g.r.corpseTown.mu.Lock()
			g.r.corpseTown.first, g.r.corpseTown.lostFrom = true, 3
			g.r.corpseTown.mu.Unlock()
			g.r.resetFirstFallback("corpse not found in town")
			tr := g.r.loop.trip
			if tr == nil || !tr.plan.Poverty || !tr.emergency {
				t.Fatalf("no poverty rebuild queued: %+v", tr)
			}
			g.r.loop.trip = nil
			g.r.resetFirstFallback("corpse not found in town")
			if g.r.loop.trip != nil {
				t.Fatal("a second poverty rebuild was queued")
			}
			// Not reset-first: the original order has its own rebuild, the fallback stays out.
			g.r.corpseTown.set(g.clock.Now(), 0)
			g.r.resetFirstFallback("corpse not found in town")
			if g.r.loop.trip != nil {
				t.Fatal("the fallback ran without reset-first")
			}
		})
	}
}

// The chore round after the pickup is queued once, and only for reset-first.
func TestResetFirstChoresAfterPickupOnce(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.set(func(w *world) { w.class = class })
		g.r.poll()
		g.r.corpseTown.set(g.clock.Now(), 0)
		g.r.resetFirstChores()
		if g.r.loop.trip != nil {
			t.Fatalf("%v: chores queued without reset-first", class)
		}
		g.r.corpseTown.mu.Lock()
		g.r.corpseTown.first = true
		g.r.corpseTown.mu.Unlock()
		g.r.resetFirstChores()
		if g.r.loop.trip == nil || g.r.loop.trip.plan.Poverty {
			t.Fatalf("%v: expected one plain chore trip, got %+v", class, g.r.loop.trip)
		}
		g.r.loop.trip = nil
		g.r.resetFirstChores()
		if g.r.loop.trip != nil {
			t.Fatalf("%v: a second chore round was queued", class)
		}
	}
}

// Card corpseolder (finding F5): after a second death the newest body is empty and the gear lies on an older one. A naked
// hero resets for it when the death log holds an unretrieved body with gear younger than gearCorpseAge; with no such body
// (none logged, too old, already retrieved, or the hero still dressed) the order stays as it was. Two classes.
func TestResetFirstForOlderDressedBody(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			name  string
			older *DeathRecord // the earlier body in the log, nil: none
			dress bool
			want  bool
		}{
			{"young dressed body", &DeathRecord{Area: 3, CorpseValue: 5000}, false, true},
			{"no older body", nil, false, false},
			{"older than the limit", &DeathRecord{Area: 3, CorpseValue: 5000}, false, false},
			{"already retrieved", &DeathRecord{Area: 3, CorpseValue: 5000, Retrieved: true}, false, false},
			{"hero still dressed", &DeathRecord{Area: 3, CorpseValue: 5000}, true, false},
		} {
			t.Run(class.String()+"/"+tc.name, func(t *testing.T) {
				g := newRig(t)
				g.r.d.CorpseTake, g.r.d.Cycler = &fakeTaker{g: g}, fakeCycler{g.w}
				g.w.set(func(w *world) {
					w.class, w.level, w.area = class, 20, 2
					if !tc.dress {
						w.items = nil // the rig dresses the hero with a weapon and body armour
					}
				})
				snap := g.r.poll()
				now := g.clock.Now()
				if tc.older != nil {
					o := *tc.older
					o.Time = now.Add(-30 * time.Minute)
					if tc.name == "older than the limit" {
						o.Time = now.Add(-gearCorpseAge - time.Minute)
					}
					g.r.dlog.add(o)
				}
				newest := DeathRecord{Time: now, Area: 2, CorpseValue: 0}
				g.r.dlog.add(newest)
				rec := &recovery{rec: newest, area: 2}
				g.r.retrievalDecision(rec, snap)
				if got := g.r.resetFirst(rec); got != tc.want {
					t.Fatalf("resetFirst = %v, want %v (target %v, area %d)", got, tc.want, rec.target, rec.area)
				}
			})
		}
	}
}

// noRestartCycler is a Cycler whose backend cannot start a fresh game (attached d2d).
type noRestartCycler struct{ fakeCycler }

func (noRestartCycler) CanNewGame() bool { return false }

// Card corpseresetlab: an attached backend cannot restart, so the order is never reset-first (the field run goes on).
func TestResetFirstSkippedWhenBackendCannotRestart(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, can := range []bool{true, false} {
			t.Run(class.String(), func(t *testing.T) {
				g := newRig(t)
				var cy Cycler = fakeCycler{g.w}
				if !can {
					cy = noRestartCycler{fakeCycler{g.w}}
				}
				g.r.d.CorpseTake, g.r.d.Cycler = &fakeTaker{g: g}, cy
				g.w.set(func(w *world) { w.class, w.level, w.area = class, 20, 2; w.items = nil })
				snap := g.r.poll()
				now := g.clock.Now()
				g.r.dlog.add(DeathRecord{Time: now.Add(-30 * time.Minute), Area: 3, CorpseValue: 5000})
				newest := DeathRecord{Time: now, Area: 2}
				g.r.dlog.add(newest)
				rec := &recovery{rec: newest, area: 2}
				g.r.retrievalDecision(rec, snap)
				if got := g.r.resetFirst(rec); got != can {
					t.Fatalf("resetFirst = %v, want %v", got, can)
				}
			})
		}
	}
}
