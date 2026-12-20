package d2dinput

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/input"
)

func TestPacer(t *testing.T) {
	path, cleanup, err := fake.TempSocket()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	srv, err := fake.New(path, fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := d2dctl.New(path, d2dctl.Options{Timeout: 2 * time.Second})
	defer c.Close()
	p := &Pacer{C: c, Chunk: 4}
	t0 := p.Now()
	p.Sleep(100 * time.Millisecond) // 3 ticks
	p.Sleep(400 * time.Millisecond) // 10 ticks in 3 chunks
	p.Sleep(0)
	if got := p.Now().Sub(t0); got != 520*time.Millisecond {
		t.Fatalf("virtual %v", got)
	}
	steps, ticks, _ := p.Stats()
	if steps != 4 || ticks != 13 || p.Err() != nil {
		t.Fatalf("steps %d ticks %d err %v", steps, ticks, p.Err())
	}
	c.Close()
	srv.Close()
	p.Sleep(80 * time.Millisecond)
	if p.Err() == nil || p.Now().Sub(t0) != 600*time.Millisecond {
		t.Fatalf("failed step must still advance: %v %v", p.Err(), p.Now().Sub(t0))
	}
}

func TestPacerFollowSurvivesGameRestart(t *testing.T) {
	p := &Pacer{}
	p.start, p.last, p.synced = 5000, 5000, true
	p.follow(8000)
	before := p.cur
	if before != 3000 {
		t.Fatalf("cur %d", before)
	}
	p.follow(200) // d2d restarted: game_ms counts from 0 again
	if p.cur < before || p.cur != 3200 {
		t.Fatalf("virtual time went back or lost the restart: %d", p.cur)
	}
	p.follow(1000)
	if p.cur != 4000 {
		t.Fatalf("cur %d", p.cur)
	}
}

func TestPacerNowIsNotZeroTime(t *testing.T) {
	p := &Pacer{synced: true}
	if p.Now().IsZero() {
		t.Fatal("virtual time 0 must not read as the zero Time")
	}
}

// AfterGame fires on the stepping goroutine after the step that reached d of virtual time; a stopped timer never fires (card
// gameclock: the game-time slice deadline of gclock.ClockTimeout).
func TestPacerAfterGame(t *testing.T) {
	path, cleanup, err := fake.TempSocket()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	srv, err := fake.New(path, fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := d2dctl.New(path, d2dctl.Options{Timeout: 2 * time.Second})
	defer c.Close()
	p := &Pacer{C: c, Chunk: 4}
	var fired, stopped int
	if _, ok := p.AfterGame(200*time.Millisecond, func() { fired++ }); !ok {
		t.Fatal("not ok")
	}
	stop, _ := p.AfterGame(100*time.Millisecond, func() { stopped++ })
	stop()
	p.Sleep(160 * time.Millisecond) // 4 ticks
	if fired != 0 {
		t.Fatalf("fired at %v", p.Now())
	}
	p.Sleep(40 * time.Millisecond)
	if fired != 1 || stopped != 0 {
		t.Fatalf("fired %d stopped %d", fired, stopped)
	}
	p.Sleep(400 * time.Millisecond)
	if fired != 1 || len(p.timers) != 0 {
		t.Fatalf("fired %d timers left %d", fired, len(p.timers))
	}
}

// Several watchers coexist: each runs at its own interval, in registration order when due together, and stop
// unregisters only its own (card lockstepalloc: the guard and the point allocator both watch).
func TestPacerWatchManyWatchers(t *testing.T) {
	path, cleanup, err := fake.TempSocket()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	srv, err := fake.New(path, fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := d2dctl.New(path, d2dctl.Options{Timeout: 2 * time.Second})
	defer c.Close()
	p := &Pacer{C: c, Chunk: 5}

	var order []string
	stopA := p.Watch(200*time.Millisecond, func() { order = append(order, "a") }) // 5 ticks
	stopB := p.Watch(200*time.Millisecond, func() { order = append(order, "b") })
	stopC := p.Watch(600*time.Millisecond, func() { order = append(order, "c") })
	defer stopC()
	p.Sleep(600 * time.Millisecond) // 15 ticks in chunks of 5: a,b at 200 and 400, then a,b,c at 600
	want := []string{"a", "b", "a", "b", "a", "b", "c"}
	if len(order) != len(want) {
		t.Fatalf("order %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order %v, want %v", order, want)
		}
	}
	stopA()
	stopA() // idempotent
	order = nil
	p.Sleep(200 * time.Millisecond)
	if len(order) != 1 || order[0] != "b" {
		t.Fatalf("after stopping a: %v", order)
	}
	stopB()
	order = nil
	p.Sleep(600 * time.Millisecond)
	if len(order) != 1 || order[0] != "c" {
		t.Fatalf("after stopping b: %v", order)
	}
}

// A key, click, hover or text under a Pacer is followed by exactly one "step 1" (the input is applied at a tick
// boundary before any read); a failed verb steps nothing; a non-Pacer clock sends no step.
func TestInputStepsOneTickUnderPacer(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(c *Controller) error
		verb string
	}{
		{"key", func(c *Controller) error { return c.Key("I") }, "key i"},
		{"click", func(c *Controller) error { return c.Click(input.Left, 11, 22) }, "click 11 22"},
		{"rclick", func(c *Controller) error { return c.Click(input.Right, 11, 22) }, "rclick 11 22"},
		{"hover", func(c *Controller) error { return c.MoveMouse(10, 20) }, "move 10 20"},
		{"text", func(c *Controller) error { return c.TypeChar('7') }, "text 7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctl, srv := rig(t, fake.Sample())
			p := &Pacer{C: ctl.C}
			ctl.Clock = p
			p.Now() // the first use reads "clock"; keep it out of the sequence under test
			if err := tc.call(ctl); err != nil {
				t.Fatal(err)
			}
			if p.ticks != 1 || p.steps != 1 {
				t.Fatalf("pacer ticks=%d steps=%d, want one step of one tick", p.ticks, p.steps)
			}
			lines := srv.Lines()
			if n := len(lines); n < 2 || lines[n-1] != "step 1" || lines[n-2] != tc.verb {
				t.Fatalf("channel saw %q, want ... %q, step 1", lines, tc.verb)
			}
		})
	}
	t.Run("failed verb no step", func(t *testing.T) {
		ctl, _ := rig(t, fake.Sample())
		p := &Pacer{C: ctl.C}
		ctl.Clock = p
		if err := ctl.Key("no-such-key"); err == nil {
			t.Fatal("want an error")
		}
		if p.steps != 0 {
			t.Fatalf("steps=%d", p.steps)
		}
	})
	t.Run("wall or fake clock no step", func(t *testing.T) {
		ctl, srv := rig(t, fake.Sample())
		if err := ctl.Key("I"); err != nil {
			t.Fatal(err)
		}
		for _, l := range srv.Lines() {
			if strings.HasPrefix(l, "step") {
				t.Fatalf("unexpected %q", l)
			}
		}
	})
}

// lateClock stands for d2denv.LateClock (the clock the bot really gives the Controller): it wraps a Pacer behind Lockstep().
type lateClock struct {
	p  *Pacer
	on bool
}

func (l *lateClock) Now() time.Time        { return l.p.Now() }
func (l *lateClock) Sleep(d time.Duration) { l.p.Sleep(d) }
func (l *lateClock) Lockstep() bool        { return l.on }

func TestInputStepsThroughLateClock(t *testing.T) {
	for _, on := range []bool{true, false} {
		ctl, _ := rig(t, fake.Sample())
		p := &Pacer{C: ctl.C}
		ctl.Clock = &lateClock{p: p, on: on}
		if err := ctl.Key("I"); err != nil {
			t.Fatal(err)
		}
		if want := map[bool]int{true: 1, false: 0}[on]; p.steps != want {
			t.Fatalf("lockstep=%v steps=%d want %d", on, p.steps, want)
		}
	}
}

// fakeStepper is a scripted Stepper: a game clock that advances 40 ms per tick, restarts (game_ms back to 0) when the
// tick counter reaches restartAt, and fails every step from failAt on. calls records the call order.
type fakeStepper struct {
	ms        int
	ticks     int
	restartAt int
	failAt    int
	calls     []string
}

func (f *fakeStepper) Clock(context.Context) (d2dctl.ClockInfo, error) {
	f.calls = append(f.calls, "clock")
	return d2dctl.ClockInfo{GameMS: f.ms, Lockstep: true}, nil
}

func (f *fakeStepper) Step(_ context.Context, n int) (d2dctl.ClockInfo, error) {
	f.calls = append(f.calls, fmt.Sprintf("step %d", n))
	if f.failAt > 0 && f.ticks >= f.failAt {
		return d2dctl.ClockInfo{}, errors.New("channel down")
	}
	if f.restartAt > 0 && f.ticks == f.restartAt {
		f.ms = 0
	}
	f.ticks += n
	f.ms += n * 40
	return d2dctl.ClockInfo{GameMS: f.ms, Lockstep: true}, nil
}

type event struct {
	label string
	at    time.Duration
}

// runScript drives one Pacer over a fixed script (every Sleep is 10 ticks, so no chunk size straddles the restart or
// the failure) and returns the virtual time at each Sleep return, the callbacks and the wall waits.
func runScript(t *testing.T, chunk int) (rets []time.Duration, evs []event, f *fakeStepper, p *Pacer, waits []time.Duration) {
	t.Helper()
	f = &fakeStepper{restartAt: 30, failAt: 60}
	p = &Pacer{C: f, Chunk: chunk, sleep: func(d time.Duration) { waits = append(waits, d) }}
	t0 := p.Now()
	rel := func() time.Duration { return p.Now().Sub(t0) }
	p.Watch(300*time.Millisecond, func() { evs = append(evs, event{"watch300", rel()}) })
	p.Watch(1000*time.Millisecond, func() { evs = append(evs, event{"watch1000", rel()}) })
	p.AfterGame(500*time.Millisecond, func() { evs = append(evs, event{"after500", rel()}) })
	p.AfterGame(1700*time.Millisecond, func() { evs = append(evs, event{"after1700", rel()}) })
	for range 7 { // sleeps 1..6 succeed (60 ticks, one restart at tick 30), the 7th hits the dead channel
		p.Sleep(400 * time.Millisecond)
		rets = append(rets, rel())
	}
	return
}

func TestPacerStepperChunkIndependence(t *testing.T) {
	r1, e1, f1, p1, w1 := runScript(t, 1)
	r50, e50, f50, p50, w50 := runScript(t, 50)

	if fmt.Sprint(r1) != fmt.Sprint(r50) {
		t.Fatalf("virtual time at Sleep return differs:\nchunk 1  %v\nchunk 50 %v", r1, r50)
	}
	// 6 ok sleeps of 400 ms, the restart at tick 30 must not lose time, the failed 7th advances by its full length.
	if want := 7 * 400 * time.Millisecond; r1[len(r1)-1] != want {
		t.Fatalf("final virtual time %v, want %v", r1[len(r1)-1], want)
	}
	// One-shot timers fire once each, in the same order, at most one Sleep chunk late. Watchers coalesce by design (at
	// most once per step), so each chunk-50 firing must have a chunk-1 firing of the same watcher within the step it covered.
	split := func(evs []event) (timers, watch []event) {
		for _, e := range evs {
			if e.label[0] == 'a' {
				timers = append(timers, e)
			} else {
				watch = append(watch, e)
			}
		}
		return
	}
	t1, w1e := split(e1)
	t50, w50e := split(e50)
	if len(t1) != 2 || len(t50) != 2 {
		t.Fatalf("timers fired %v / %v", t1, t50)
	}
	for i := range t1 {
		if late := t50[i].at - t1[i].at; t1[i].label != t50[i].label || late < 0 || late >= 400*time.Millisecond {
			t.Fatalf("timer %d: chunk 1 %v, chunk 50 %v", i, t1[i], t50[i])
		}
	}
	if len(w50e) == 0 || len(w50e) > len(w1e) {
		t.Fatalf("watch firings chunk 1 %v, chunk 50 %v", w1e, w50e)
	}
	for _, w := range w50e {
		ok := false
		for _, v := range w1e {
			if v.label == w.label && v.at <= w.at && w.at-v.at < 400*time.Millisecond {
				ok = true
			}
		}
		if !ok {
			t.Fatalf("chunk-50 firing %v has no chunk-1 firing within one step: %v", w, w1e)
		}
	}

	// error path: kept, first one wins, the wall wait equals the virtual time lost, and it is injected (no real sleep).
	for _, p := range []*Pacer{p1, p50} {
		if p.Err() == nil || p.Err().Error() != "channel down" {
			t.Fatalf("err %v", p.Err())
		}
	}
	if len(w1) != 1 || len(w50) != 1 || w1[0] != 400*time.Millisecond || w50[0] != 400*time.Millisecond {
		t.Fatalf("waits %v %v", w1, w50)
	}
	s1, k1, _ := p1.Stats()
	s50, k50, _ := p50.Stats()
	if k1 != 60 || k50 != 60 || s1 != 61 || s50 != 7 {
		t.Fatalf("steps/ticks chunk1 %d/%d chunk50 %d/%d", s1, k1, s50, k50)
	}
	// call order: one clock read first (sync), then only steps; chunk 1 steps 1 tick, chunk 50 steps the whole Sleep.
	if f1.calls[0] != "clock" || f1.calls[1] != "step 1" || f50.calls[0] != "clock" || f50.calls[1] != "step 10" {
		t.Fatalf("call order %v / %v", f1.calls[:3], f50.calls[:3])
	}
	for _, c := range f1.calls[1:] {
		if c != "step 1" {
			t.Fatalf("unexpected call %q", c)
		}
	}
}

func TestPacerClaimsOwnerOnFirstSleep(t *testing.T) {
	var buf bytes.Buffer
	oc := d2dctl.NewOwnerCheck(&buf)
	p := &Pacer{C: ownerStepper{oc: oc}}
	p.Sleep(TickDur)
	if !strings.Contains(buf.String(), "owns the tick") {
		t.Fatalf("first Sleep must claim the tick: %q", buf.String())
	}
	done, done2 := make(chan struct{}), make(chan struct{})
	go func() { defer close(done); p.Sleep(TickDur) }()
	<-done
	if !strings.Contains(buf.String(), "OFF verb=sleep") {
		t.Fatalf("a Sleep from another goroutine must be logged: %q", buf.String())
	}
	go func() { defer close(done2); p.Watch(time.Second, func() {}) }()
	<-done2
	if !strings.Contains(buf.String(), "OFF verb=watch") {
		t.Fatalf("a Watch from another goroutine must be logged: %q", buf.String())
	}
}

type ownerStepper struct{ oc *d2dctl.OwnerCheck }

func (ownerStepper) Step(context.Context, int) (d2dctl.ClockInfo, error) {
	return d2dctl.ClockInfo{}, nil
}
func (ownerStepper) Clock(context.Context) (d2dctl.ClockInfo, error) { return d2dctl.ClockInfo{}, nil }
func (s ownerStepper) OwnerCheck() *d2dctl.OwnerCheck                { return s.oc }
