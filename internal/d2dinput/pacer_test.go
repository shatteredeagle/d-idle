package d2dinput

import (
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
