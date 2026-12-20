package d2dinput

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2dctl"
)

// TickDur is one world tick of d2d (25 Hz, V docs/d2d-fork.md section 2).
const TickDur = 40 * time.Millisecond

// Stepper is the tick-synchronous seam under the Pacer: step the game n ticks and read its clock. The devctl client is
// today's only implementation; an in-process or game-connection driver can replace it without touching the Pacer's
// callers (docs/research/devctl-exit-plan-2026-12-19.md section 3.4). Step returns the clock after the step.
type Stepper interface {
	Step(ctx context.Context, n int) (d2dctl.ClockInfo, error)
	Clock(ctx context.Context) (d2dctl.ClockInfo, error)
}

var _ Stepper = (*d2dctl.Client)(nil)

func (p *Pacer) ownerOff(verb string) {
	if oc, ok := p.C.(ownerChecker); ok {
		oc.OwnerCheck().Off(verb)
	}
}

// ownerChecker is implemented by a Stepper that carries the log-only owner check (D2DCTL_OWNER_LOG, d2dctl.OwnerCheck).
type ownerChecker interface{ OwnerCheck() *d2dctl.OwnerCheck }

// Pacer is a clock for a lockstep d2d: Sleep does not wait, it steps the game by the equivalent number of ticks, and
// Now is the game's virtual time, so deadlines and stall timers in nav and MoveTo behave as in real time while the
// loop runs at lockstep speed. It satisfies env.Clock and input.Clock. A game that is not in lockstep mode does not
// move on "step"; use it only with the fork's --lockstep.
type Pacer struct {
	C   Stepper
	Ctx context.Context // nil: Background
	// Chunk caps ticks per "step" call (0: 50), so one call stays well inside the client timeout.
	Chunk int
	// Base is the wall time that virtual time zero maps to (zero: the Unix epoch, which keeps logs reproducible).
	Base time.Time

	lastOK atomic.Int64 // wall unix nanos of the last successful step (read without the lock: a step can run for seconds)
	mu     sync.Mutex
	start  int // game_ms that virtual time (less carry) counts from
	carry  int // virtual ms accumulated before the game's clock last restarted
	last   int // last game_ms seen
	cur    int // virtual ms since the first use
	synced bool
	steps  int
	ticks  int
	err    error
	watch  []*watcher          // Watch registrations, in registration order
	timers []*gameTimer        // AfterGame registrations, fired on the stepping goroutine
	sleep  func(time.Duration) // wall wait after a failed step (nil: time.Sleep); tests inject it
}

func (p *Pacer) ctx() context.Context {
	if p.Ctx != nil {
		return p.Ctx
	}
	return context.Background()
}

func (p *Pacer) sync() {
	if p.synced {
		return
	}
	p.synced = true
	if ci, err := p.C.Clock(p.ctx()); err == nil {
		p.start, p.last = ci.GameMS, ci.GameMS
	} else if p.err == nil {
		p.err = err
	}
}

// Now is Base plus the virtual time that passed since the Pacer's first use.
func (p *Pacer) Now() time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sync()
	return p.base().Add(time.Duration(p.cur) * time.Millisecond)
}

func (p *Pacer) base() time.Time {
	if p.Base.IsZero() {
		return time.Unix(0, 0) // the zero Time would read as "unset" to every IsZero check at virtual time 0
	}
	return p.Base
}

// follow maps a game_ms reading to virtual time. A d2d restarted by the failsafe ladder counts game_ms from 0 again;
// without the carry virtual time would jump back and every stall timer would go negative.
func (p *Pacer) follow(gameMS int) {
	if gameMS < p.last {
		p.carry, p.start = p.cur, 0
	}
	p.last = gameMS
	p.cur = p.carry + gameMS - p.start
}

// Sleep advances the game by ceil(d / 40 ms) ticks (at least one for d > 0). When a step fails the virtual clock
// still advances by d and d also passes in wall time (so timeouts fire, in real time, instead of looping forever or
// racing); the error is kept for Err. A watcher (Watch) runs on this goroutine after the chunk that crossed its interval.
func (p *Pacer) Sleep(d time.Duration) {
	if d <= 0 {
		return
	}
	if oc, ok := p.C.(ownerChecker); ok {
		oc.OwnerCheck().Claim() // the first goroutine to sleep owns the tick; a later one is logged (nil check: off)
	}
	n := int((d + TickDur - 1) / TickDur)
	chunk := p.Chunk
	if chunk <= 0 {
		chunk = 50
	}
	for n > 0 {
		k := min(n, chunk)
		p.mu.Lock()
		p.sync()
		ci, err := p.C.Step(p.ctx(), k)
		p.steps++
		if err != nil {
			if p.err == nil {
				p.err = err
			}
			lost := n * int(TickDur/time.Millisecond)
			p.carry += lost
			p.cur += lost
			due := p.dueTimers()
			p.mu.Unlock()
			for _, fn := range due {
				fn()
			}
			// A dead channel must not race the virtual clock: live (D2DPACE) the vanished socket let 27000 virtual
			// seconds pass in 5 wall minutes, every no-progress timer fired at once and the ladder burned its rungs
			// in a second. Wait the real time too, so an outage is timed as in real time.
			wait := p.sleep
			if wait == nil {
				wait = time.Sleep
			}
			wait(time.Duration(lost) * time.Millisecond)
			return
		}
		p.ticks += k
		p.lastOK.Store(time.Now().UnixNano())
		p.follow(ci.GameMS)
		due := p.dueTimers()
		watch := p.dueWatch()
		p.mu.Unlock()
		for _, t := range due {
			t()
		}
		for _, fn := range watch {
			fn()
		}
		n -= k
	}
}

// watcher is one Watch registration: fn runs on the stepping goroutine when virtual time crosses a multiple of every.
type watcher struct {
	every int // ms
	last  int // virtual ms when it last ran (or was registered)
	fn    func()
	busy  bool // fn is running: a Sleep inside fn steps but does not re-enter it
}

// Watch registers fn to run, on the goroutine that steps the game, right after the step with which virtual time crossed
// a multiple of every (at most once per Sleep chunk). It replaces the "sleep every, then look" goroutine of a watchdog
// (the runner's guard) under lockstep: a goroutine that sleeps on this clock would step the game by itself, and the
// order in which its steps and reads interleave with the acting goroutine's is scheduling, not game state, so two
// same-seed runs diverge at the first action (docs/d2d-determinism.md). fn may call Sleep (it steps more) but is not
// re-entered. Several watchers coexist (the guard and the point allocator); those due after one step run in
// registration order. The returned stop unregisters only this one.
func (p *Pacer) Watch(every time.Duration, fn func()) (stop func()) {
	p.ownerOff("watch")
	p.mu.Lock()
	defer p.mu.Unlock()
	w := &watcher{every: max(int(every/time.Millisecond), 1), last: p.cur, fn: fn}
	p.watch = append(p.watch, w)
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		for i, x := range p.watch {
			if x == w {
				p.watch = append(p.watch[:i:i], p.watch[i+1:]...)
				return
			}
		}
	}
}

// dueWatch (caller holds mu) returns the fns of the watchers whose interval was crossed since they last ran.
func (p *Pacer) dueWatch() []func() {
	var due []func()
	for _, w := range p.watch {
		if w.busy || p.cur/w.every == w.last/w.every {
			continue
		}
		w.last = p.cur
		w.busy = true
		due = append(due, func() {
			defer func() {
				p.mu.Lock()
				w.busy = false
				p.mu.Unlock()
			}()
			w.fn()
		})
	}
	return due
}

// gameTimer is one AfterGame registration: fn runs once when virtual time reaches at (ms).
type gameTimer struct {
	at int
	fn func()
}

// AfterGame runs fn once, on the goroutine that steps the game, right after the step with which d of virtual time has passed
// (at most one Sleep chunk late). It is the game-time deadline of gclock.ClockTimeout: a wall timer does not follow virtual
// time (the lab steps about ten game seconds per wall second), and a timer goroutine would make two same-seed runs diverge
// (docs/d2d-determinism.md). fn must not block; it may call stop. ok is always true.
func (p *Pacer) AfterGame(d time.Duration, fn func()) (stop func(), ok bool) {
	p.ownerOff("aftergame")
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sync()
	t := &gameTimer{at: p.cur + max(int(d/time.Millisecond), 0), fn: fn}
	p.timers = append(p.timers, t)
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		for i, x := range p.timers {
			if x == t {
				p.timers = append(p.timers[:i], p.timers[i+1:]...)
				return
			}
		}
	}, true
}

// dueTimers (caller holds mu) removes and returns the fns of the timers virtual time has reached, in registration order.
func (p *Pacer) dueTimers() []func() {
	var due []func()
	keep := p.timers[:0]
	for _, t := range p.timers {
		if p.cur >= t.at {
			due = append(due, t.fn)
		} else {
			keep = append(keep, t)
		}
	}
	clear(p.timers[len(keep):])
	p.timers = keep
	return due
}

// Stats returns the step calls and ticks stepped so far, and the virtual time elapsed.
func (p *Pacer) Stats() (steps, ticks int, virtual time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.steps, p.ticks, time.Duration(p.cur) * time.Millisecond
}

// LastStep is the wall time the last step succeeded (zero before the first).
func (p *Pacer) LastStep() time.Time {
	n := p.lastOK.Load()
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n)
}

// Err is the first channel error a Sleep or Now hit (they cannot return one).
func (p *Pacer) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}
