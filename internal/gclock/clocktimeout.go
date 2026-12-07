package gclock

import (
	"context"
	"sync"
	"time"
)

// GameTimer is a clock whose time advances only when it is stepped (the lockstep lab clock, d2denv.LateClock over
// d2dinput.Pacer). AfterGame runs fn once, on the goroutine that steps the clock, after the step with which d of its own
// time has passed; ok is false when the clock is not stepped right now (a wall clock, a lab clock before lockstep is
// detected), and the caller falls back to a wall deadline.
type GameTimer interface {
	AfterGame(d time.Duration, fn func()) (stop func(), ok bool)
}

// BackstopFactor bounds a game-time deadline in wall time too: a stepped clock that stops being stepped (a hang that never
// sleeps, a dead channel) still ends the context after BackstopFactor*d of wall time. At the lab's usual pace (about ten game
// seconds per wall second, docs/probes/wallclock-vs-gameclock-2026-12-07.md) the game deadline is always first.
const BackstopFactor = 8

// ClockTimeout is WithTimeout for a decision cadence that must be the same number of GAME seconds wherever the bot runs: a
// boss attack slice, a bounded fight, a bounded retreat step. On a clock that implements GameTimer and is stepped (the
// lockstep lab), the context ends after d of that clock's time, on the stepping goroutine (deterministic, like
// d2denv.LateClock.StopAfter); its Err is context.DeadlineExceeded. On any other clock it is gclock.WithTimeout: the wall
// deadline scaled by D2BOT_TIMESCALE, unchanged for the real-time product (k = 1).
//
// Before this a slice of 1 s ran on the wall clock in the lockstep lab and covered about 10 s of game time (V lab job
// 20261207-075816-3229d3-208cb0: 11.4, 9.1 and 10.0 s), so every check the caller makes between slices came ten times later
// than in the product.
func ClockTimeout(ctx context.Context, clk any, d time.Duration) (context.Context, context.CancelFunc) {
	gt, ok := clk.(GameTimer)
	if !ok || d <= 0 {
		return WithTimeout(ctx, d)
	}
	c := &gameCtx{parent: ctx, done: make(chan struct{})}
	stopGame, ok := gt.AfterGame(d, func() { c.end(context.DeadlineExceeded) })
	if !ok {
		return WithTimeout(ctx, d)
	}
	wall := time.AfterFunc(BackstopFactor*d, func() { c.end(context.DeadlineExceeded) })
	stopParent := context.AfterFunc(ctx, func() { c.end(ctx.Err()) })
	stops := func() {
		stopGame()
		wall.Stop()
		stopParent()
	}
	c.mu.Lock()
	c.stops = stops
	ended := c.err != nil
	c.mu.Unlock()
	if ended { // the parent ended or the backstop fired before the stops were in place
		stops()
	}
	return c, func() { c.end(context.Canceled) }
}

// gameCtx is the context ClockTimeout returns on a stepped clock. Its Done channel is its own, so contexts derived from it
// read its Err (context.DeadlineExceeded at the game deadline, the parent's error when the parent ends first).
type gameCtx struct {
	parent context.Context
	done   chan struct{}
	once   sync.Once
	mu     sync.Mutex
	err    error
	stops  func()
}

func (c *gameCtx) Deadline() (time.Time, bool) { return c.parent.Deadline() }
func (c *gameCtx) Done() <-chan struct{}       { return c.done }
func (c *gameCtx) Value(key any) any           { return c.parent.Value(key) }

func (c *gameCtx) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func (c *gameCtx) end(err error) {
	c.once.Do(func() {
		if pe := c.parent.Err(); pe != nil {
			err = pe
		}
		c.mu.Lock()
		c.err = err
		stops := c.stops
		c.mu.Unlock()
		close(c.done)
		if stops != nil {
			stops()
		}
	})
}
