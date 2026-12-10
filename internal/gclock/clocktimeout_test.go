package gclock

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// stepped is a GameTimer whose time moves only in step (the shape of the lockstep lab clock).
type stepped struct {
	mu     sync.Mutex // stop runs on AfterFunc and timer goroutines while the test steps
	now    time.Duration
	timers []*steppedTimer
	off    bool // not stepped: AfterGame says no
}

type steppedTimer struct {
	at time.Duration
	fn func()
}

func (s *stepped) AfterGame(d time.Duration, fn func()) (func(), bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.off {
		return nil, false
	}
	t := &steppedTimer{at: s.now + d, fn: fn}
	s.timers = append(s.timers, t)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		t.fn = nil
	}, true
}

func (s *stepped) step(d time.Duration) {
	s.mu.Lock()
	s.now += d
	var due []func()
	for _, t := range s.timers {
		if t.fn != nil && s.now >= t.at {
			due = append(due, t.fn)
			t.fn = nil
		}
	}
	s.mu.Unlock()
	for _, fn := range due {
		fn()
	}
}

func TestClockTimeoutEndsOnGameTime(t *testing.T) {
	s := &stepped{}
	ctx, cancel := ClockTimeout(context.Background(), s, time.Second)
	defer cancel()
	child, cc := context.WithCancel(ctx)
	defer cc()
	for i := 0; i < 24; i++ { // 960 ms of game time, however little wall time it takes
		s.step(40 * time.Millisecond)
		if ctx.Err() != nil {
			t.Fatalf("ended after %v of game time, want 1s", s.now)
		}
	}
	s.step(40 * time.Millisecond)
	select {
	case <-ctx.Done():
	default:
		t.Fatal("not done at 1s of game time")
	}
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("Err %v, want DeadlineExceeded", ctx.Err())
	}
	<-child.Done()
	if !errors.Is(child.Err(), context.DeadlineExceeded) {
		t.Fatalf("derived context Err %v, want DeadlineExceeded", child.Err())
	}
}

func TestClockTimeoutParentAndCancel(t *testing.T) {
	s := &stepped{}
	parent, pc := context.WithCancel(context.Background())
	ctx, cancel := ClockTimeout(parent, s, time.Second)
	defer cancel()
	pc()
	<-ctx.Done()
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatalf("parent cancel: Err %v", ctx.Err())
	}
	ctx2, cancel2 := ClockTimeout(context.Background(), s, time.Second)
	cancel2()
	if !errors.Is(ctx2.Err(), context.Canceled) {
		t.Fatalf("cancel: Err %v", ctx2.Err())
	}
	s.step(2 * time.Second) // a stopped timer must not fire
	if !errors.Is(ctx2.Err(), context.Canceled) {
		t.Fatalf("after cancel the game timer changed Err to %v", ctx2.Err())
	}
}

// A clock that is not stepped (a wall clock, the product) keeps the wall deadline of WithTimeout.
func TestClockTimeoutFallsBackToTheWall(t *testing.T) {
	for _, clk := range []any{nil, struct{}{}, &stepped{off: true}} {
		before := time.Now()
		ctx, cancel := ClockTimeout(context.Background(), clk, 40*time.Second)
		dl, ok := ctx.Deadline()
		cancel()
		if !ok || dl.Sub(before) < 39*time.Second {
			t.Errorf("%T: deadline %v ok %v, want the wall deadline", clk, dl.Sub(before), ok)
		}
	}
}
