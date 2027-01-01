package boss

import (
	"context"
	"reflect"
	"testing"
	"time"

	"d2lod-bot/internal/gclock"
)

// paceClock is a lockstep-shaped clock over the duel's game time (card gameclock): every fighter step of 500 ms advances game
// time by 500 ms and the wall by 500 ms / k (k game seconds per wall second; the lab ran about 10, V lab job
// 20261207-075816-3229d3-208cb0). It is a gclock.GameTimer, like d2denv.LateClock under lockstep.
type paceClock struct {
	d     *duel
	k     float64
	wall  time.Duration
	game  []paceTimer // at = game time
	walls []paceTimer // at = wall time (the old slice)
}

type paceTimer struct {
	at time.Time
	fn func()
}

func (c *paceClock) AfterGame(d time.Duration, fn func()) (func(), bool) {
	c.game = append(c.game, paceTimer{at: c.d.now.Add(d), fn: fn})
	i := len(c.game) - 1
	return func() { c.game[i].fn = nil }, true
}

func (c *paceClock) afterWall(d time.Duration, fn func()) {
	c.walls = append(c.walls, paceTimer{at: time.Unix(0, 0).Add(c.wall + d), fn: fn})
}

func (c *paceClock) step(game time.Duration) {
	c.wall += time.Duration(float64(game) / c.k)
	fire := func(ts []paceTimer, now time.Time) {
		for i := range ts {
			if ts[i].fn != nil && !now.Before(ts[i].at) {
				fn := ts[i].fn
				ts[i].fn = nil
				fn()
			}
		}
	}
	fire(c.game, c.d.now)
	fire(c.walls, time.Unix(0, 0).Add(c.wall))
}

// paceDuel is the duel whose Attack runs the way the boss adapters run Fighter.Kill: a loop of steps under a slice context.
// wallSlice reproduces the old adapters (the slice on the wall clock); otherwise the slice is gclock.ClockTimeout.
type paceDuel struct {
	*duel
	clk       *paceClock
	wallSlice bool
	slices    []time.Duration // game time of every slice that ran to its end: the gap between two checks of the runner
}

func (p *paceDuel) Attack(ctx context.Context, id uint32, slice time.Duration) error {
	var sctx context.Context
	var cancel context.CancelFunc
	if p.wallSlice {
		sctx, cancel = context.WithCancel(ctx)
		p.clk.afterWall(slice, cancel)
	} else {
		sctx, cancel = gclock.ClockTimeout(ctx, p.clk, slice)
	}
	defer cancel()
	p.logf("attack %d", id)
	t0 := p.now
	for {
		alive := p.mons[0].Alive()
		err := p.duel.step(id)
		p.clk.step(500 * time.Millisecond)
		if err != nil || alive && !p.mons[0].Alive() {
			return err
		}
		if sctx.Err() != nil {
			p.slices = append(p.slices, p.now.Sub(t0))
			return nil
		}
	}
}

// One fighter step of the duel (the body of duel.Attack's loop).
func (d *duel) step(id uint32) error {
	d.now = d.now.Add(500 * time.Millisecond)
	d.acc += 500 * time.Millisecond
	for _, m := range d.mons {
		if m.ID != id || !m.Alive() {
			continue
		}
		m.hp -= d.heroPctPerS / 2
		m.LifePct = max0(m.hp)
		if m.hp <= 0 {
			m.Mode, m.LifePct = 0, 0
			return nil
		}
	}
	if d.acc >= d.every {
		d.acc -= d.every
		d.life -= d.hit
		if d.life <= 0 {
			return ErrDead
		}
	}
	if d.life*100/d.max <= d.chickenAt {
		d.logf("fighter-chicken")
		return ErrChicken
	}
	return nil
}

// The boss runner reads its lines (retreat, drink, hazards) between attack slices, so its check cadence is the slice length in
// GAME time. With the slice on gclock.ClockTimeout it is the row's sliceMs at 1x and at 10x, and the whole run (every decision,
// every phase) is the same at both paces; the old wall slice gave 10 game seconds per slice at 10x and was the product's at 1x.
// Paladin and Sorceress rows.
func TestSliceCadenceIsGameTime(t *testing.T) {
	keepPercentRetreat(t)
	type out struct {
		log    []string
		slices []time.Duration
		err    error
	}
	run := func(class string, melee bool, life, dps int, k float64, wall bool) out {
		d := newDuel(life, 45, dps, melee)
		d.class = class
		p := &paceDuel{duel: d, clk: &paceClock{d: d, k: k}, wallSlice: wall}
		s := andariel()
		s.Kite = nil
		_, err := Run(context.Background(), s, d.fake, p, Opts{RetreatForce: true, Behaviour: true})
		return out{d.log, p.slices, err}
	}
	for _, c := range []struct {
		class     string
		melee     bool
		life, dps int
	}{
		{"paladin", true, 250, 5},
		{"sorceress", false, 170, 3},
	} {
		e, ok, err := pickEncounter(NameAndariel, Hero{Class: c.class, Melee: c.melee})
		if !ok || err != nil || e.SliceMs <= 0 {
			t.Fatalf("%s: no row with a slice (%v)", c.class, err)
		}
		want := time.Duration(e.SliceMs) * time.Millisecond
		g1 := run(c.class, c.melee, c.life, c.dps, 1, false)
		g10 := run(c.class, c.melee, c.life, c.dps, 10, false)
		if len(g1.slices) == 0 {
			t.Fatalf("%s: no slice ran to its end: %v", c.class, g1.log)
		}
		for _, o := range []out{g1, g10} {
			for _, s := range o.slices {
				if s != want {
					t.Errorf("%s game slice: %v of game time between two runner checks, want %v (all %v)", c.class, s, want, o.slices)
					break
				}
			}
		}
		if !reflect.DeepEqual(g1, g10) {
			t.Errorf("%s: the run differs between 1x and 10x with game slices:\n1x  %v %v\n10x %v %v", c.class, g1.err, g1.log, g10.err, g10.log)
		}
		// The old wall slice: the product's cadence at 1x, ten times longer in game time at 10x (the fidelity bug).
		w1 := run(c.class, c.melee, c.life, c.dps, 1, true)
		if !reflect.DeepEqual(w1, g1) {
			t.Errorf("%s: at 1x the game slice must behave like the wall slice:\nwall %v %v\ngame %v %v", c.class, w1.err, w1.log, g1.err, g1.log)
		}
		w10 := run(c.class, c.melee, c.life, c.dps, 10, true)
		for _, s := range w10.slices {
			if s < 9*want {
				t.Errorf("%s wall slice at 10x: %v of game time, want about %v (the model of the lab bug)", c.class, s, 10*want)
				break
			}
		}
		// In this model the long slice loses the run (death or leave inside one slice) that the game slice wins.
		if g1.err != nil || w10.err == nil {
			t.Errorf("%s: game slices end %v, wall slices at 10x end %v; want a kill and a lost run", c.class, g1.err, w10.err)
		}
	}
}
