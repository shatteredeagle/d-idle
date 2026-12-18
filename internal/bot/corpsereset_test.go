package bot

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/goals"
)

// fakeTaker is the corpse click of the d2d adapter: in town after a fresh game it puts the gear back on the body.
type fakeTaker struct {
	g       *rig
	always  bool         // the corpse lies in town from the start (a death the bot never tracked); else only after a fresh game
	taken   atomic.Bool  // the corpse is gone once clicked
	calls   atomic.Int32 // read by the test goroutine while the bot goroutine clicks
	misses  int32        // the first misses clicks in town report found but the gear stays on the body (the click did not land)
	pending atomic.Bool  // the click that took the body ran while the pending pickup was still on
	tried   atomic.Int32 // clicks in town of the new game
	late    bool         // the body is gone at the click but the gear is on the hero a step later (lockstep)
}

func (f *fakeTaker) TakeCorpse(ctx context.Context, area int) (bool, error) {
	if area != 1 || !f.always && f.g.w.count("newgame") == 0 {
		return false, nil // in the field the corpse is gone with the game's ground: nothing to click
	}
	if f.tried.Add(1) <= f.misses {
		return true, nil // listed and clicked, the body stays (what the old wire reported as found)
	}
	if !f.taken.CompareAndSwap(false, true) {
		return false, nil
	}
	f.calls.Add(1)
	if p, _, _, _ := f.g.r.corpseTown.get(); p {
		f.pending.Store(true) // the taking click came from the pending pickup, not from the standing sweep
	}
	f.g.w.call("takecorpse")
	put := func() { f.g.w.set(func(w *world) { w.items = append(w.items, gearUnit()) }) }
	if f.late {
		base := f.g.w.snaps.Load()
		go func() { // the gear shows once the bot has read the world again after the click
			for f.g.w.snaps.Load() <= base {
				time.Sleep(100 * time.Microsecond)
			}
			put()
		}()
	} else {
		put()
	}
	return true, nil
}

// User request 2026-11-25: a corpse that three tries in the field could not fetch is not given up (all four deaths so far
// were abandoned, the hero lay naked and wore junk). The bot starts a fresh game, the game moves the corpse to town (V d2d), and
// the first thing in the new game is the click on it. Two classes. Must fail without the reset: the old code abandoned it.
func TestCorpseResetAfterFailedTriesAndTakenInTown(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, late := range []bool{false, true} {
			testCorpseTownPickup(t, class, late)
		}
	}
}

// Fable review D (GK 6150-6152): the gear arrives one step after the click. The pickup must log "recovered in town", clear the
// pending state without a counted try, run afterTownPickup and mark the death record retrieved. Two classes.
func testCorpseTownPickup(t *testing.T, class d2.Class, late bool) {
	{
		t.Run(fmt.Sprintf("%v/late=%v", class, late), func(t *testing.T) {
			var tk *fakeTaker
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Bot.CorpseResetFirst = 0 }) // the field tries are the original order
			tk = &fakeTaker{g: g, late: late}
			g.r.d.CorpseTake = tk
			g.r.d.Cycler = fakeCycler{g.w}
			g.mover.exploreFn = blockExplore
			g.w.set(func(w *world) {
				w.class = class
				w.level = 3
				w.area = 2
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
			g.waitFor("three tries", func() bool { return g.w.count("back 2") >= 3 })
			g.waitFor("fresh game", func() bool { return g.w.count("newgame") > 0 })
			g.waitFor("corpse taken in town", func() bool { return tk.calls.Load() > 0 })
			if g.w.count("back 2") != 3 {
				t.Fatalf("%d field tries, want 3: %s", g.w.count("back 2"), g.w.log())
			}
			if g.w.count("takecorpse") != 1 {
				t.Fatalf("corpse clicked %d times: %s", g.w.count("takecorpse"), g.w.log())
			}
			g.waitFor("pending cleared", func() bool { p, _, _, _ := g.r.corpseTown.get(); return !p })
			p, _, _, tries := g.r.corpseTown.get()
			if p || tries != 0 {
				t.Fatalf("pending %v tries %d after the pickup", p, tries)
			}
			g.waitFor("record retrieved", func() bool {
				g.r.obMu.Lock()
				defer g.r.obMu.Unlock()
				lr := g.r.dlog.last()
				return lr != nil && lr.Retrieved && !lr.Abandoned
			})
		})
	}
}

// Without a taker (a backend that cannot click the corpse) nothing is reset: the corpse stays abandoned as before.
func TestCorpseNoResetWithoutTaker(t *testing.T) {
	g := newRig(t)
	g.r.d.Cycler = fakeCycler{g.w}
	g.mover.exploreFn = blockExplore
	g.w.set(func(w *world) { w.level = 3; w.area = 2; w.x, w.y = 300, 310; w.items = append(w.items, gearUnit()) })
	g.run()
	defer g.finish()
	g.r.Start(farm("Blood Moor"))
	g.waitFor("in field", func() bool { return g.w.count("explore") > 0 })
	die(g)
	g.waitFor("death", func() bool { return len(g.events(goals.EvDeath)) == 1 })
	respawn(g)
	g.w.set(func(w *world) { w.x, w.y = 300, 310 })
	g.waitFor("three tries", func() bool { return g.w.count("back 2") >= 3 })
	g.waitFor("work resumes", func() bool { return g.r.State() == StateClearing })
	if g.w.count("newgame") != 0 {
		t.Fatalf("reset without a corpse taker: %s", g.w.log())
	}
}

// V live 2026-11-25: five pieces lay in the Rogue Encampment for hours, a corpse of a death the bot never tracked. Standing in town
// the bot clicks any corpse that carries items, tracked or not. Two classes. Must fail without the standing sweep.
func TestStandingSweepTakesAnUntrackedCorpseInTown(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		tk := &fakeTaker{g: g, always: true}
		g.r.d.CorpseTake = tk
		g.mover.exploreFn = blockExplore
		g.w.set(func(w *world) { w.class = class; w.area = 1 })
		g.run()
		g.r.Start(farm("Blood Moor"))
		g.waitFor("corpse taken", func() bool { return tk.calls.Load() > 0 })
		g.finish()
		if g.w.count("takecorpse") != 1 {
			t.Fatalf("%v: corpse clicked %d times: %s", class, g.w.count("takecorpse"), g.w.log())
		}
	}
}

// V live 2026-11-24 20:52 EST: the death record said Equipped 0 and corpse value 0 with five pieces on the corpse. One snapshot
// that reads no worn gear must not zero the record: the high mark of the last two minutes stands in. Two classes.
func TestOneEmptyWornReadDoesNotZeroTheDeathRecord(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.set(func(w *world) {
			w.class = class
			w.level = 3
			w.area = 2
			w.items = append(w.items, gearUnit(), gearUnit())
		})
		g.r.poll()
		g.w.set(func(w *world) {
			var keep []d2.Unit
			for _, u := range w.items {
				if u.Item.Where != d2.ContEquipment {
					keep = append(keep, u)
				}
			}
			w.items = keep
		})
		g.r.poll()
		g.r.obMu.Lock()
		a := g.r.ob.alive
		g.r.obMu.Unlock()
		if a.equip < 2 || a.kit.Equipped < 2 || a.equipValue <= 0 {
			t.Fatalf("%v: record reads equip %d kit %d value %d after one empty read", class, a.equip, a.kit.Equipped, a.equipValue)
		}
	}
}

// gearB 2026-12-17: the three pending tries were spent within about 2 s of the new game (found reported for a click that did not
// take the body) and the pickup was given up, 1 of 42 worked. Clicks that miss inside the load grace, and a few after it, must
// not end the pending pickup before the body is taken. Two classes. Must fail with tries counted from the first click.
func TestCorpseTownMissesInsideGraceDoNotSpendTheTries(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := newRig(t)
			tk := &fakeTaker{g: g, misses: 5}
			g.r.d.CorpseTake = tk
			g.r.d.Cycler = fakeCycler{g.w}
			g.mover.exploreFn = blockExplore
			g.w.set(func(w *world) {
				w.class = class
				w.level = 3
				w.area = 2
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
			g.waitFor("fresh game", func() bool { return g.w.count("newgame") > 0 })
			g.waitFor("corpse taken in town", func() bool { return tk.calls.Load() > 0 })
			if !tk.pending.Load() {
				t.Fatalf("the pending pickup was given up before the body was taken (the standing sweep took it): %s", g.w.log())
			}
		})
	}
}

// Fable review D: the poverty trip queued for the failed field retrieval is dropped once the town pickup worked, and the
// death record of that death reads retrieved. A trip of another kind stays. Two classes.
func TestCorpseRetrievedDropsThePovertyTripAndMarksTheRecord(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.set(func(w *world) { w.class = class })
		at := time.Unix(1000, 0)
		g.r.dlog.Records = append(g.r.dlog.Records, DeathRecord{Time: at, Abandoned: true, Why: whyRetrievalFailed})
		g.r.corpseTown.set(at, 0)
		g.r.corpseTown.deathAt = at
		g.r.loop.trip = &trip{plan: ChorePlan{Poverty: true}, emergency: true}
		g.r.corpseRetrieved()
		if g.r.loop.trip != nil {
			t.Fatalf("%v: the poverty trip stayed", class)
		}
		if lr := g.r.dlog.last(); !lr.Retrieved || lr.Abandoned {
			t.Fatalf("%v: record %+v", class, *lr)
		}
		g.r.loop.trip = &trip{plan: ChorePlan{Heal: true}}
		g.r.corpseRetrieved()
		if g.r.loop.trip == nil {
			t.Fatalf("%v: a heal trip was dropped", class)
		}
	}
}
