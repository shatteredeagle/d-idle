package main

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/points"
)

// allocLockstepDesk is a desk locked to a real plan table (internal/plandata through allocWire) that spends stat
// points only, and records the virtual time of every spend.
func allocLockstepDesk(t *testing.T, class d2.Class, className, build string, now func() time.Duration, spends *[]time.Duration) *points.Desk {
	t.Helper()
	w := testAllocWire(t)
	var mu sync.Mutex
	p := &d2.Player{Class: class, Level: 5, StatPoints: 20, Strength: 10, Dexterity: 25, Vitality: 10, Energy: 35}
	cfg := points.Config{
		Hero: "Lockstepy", T: points.Tables{Classes: []*data.CharClass{{Name: className, Code: "x", Str: 10, Dex: 25, Vit: 10, Int: 35, LifePerVit: 8, StaminaPerVit: 4, ManaPerEnergy: 8}}},
		Player: func() *d2.Player { mu.Lock(); defer mu.Unlock(); q := *p; return &q },
		Fresh:  func(context.Context) (*d2.Player, error) { mu.Lock(); defer mu.Unlock(); q := *p; return &q, nil },
		Verbs:  func() points.Verbs { return points.Verbs{Stat: true, Skill: true, Via: "test"} },
		SpendStat: func(context.Context, int) error {
			mu.Lock()
			defer mu.Unlock()
			p.StatPoints--
			*spends = append(*spends, now())
			return nil
		},
		Builds: w.builds, Next: w.next, OffBuild: w.offBuild,
		Sleep: func(context.Context, time.Duration) error { return nil },
	}
	d := points.NewDesk(cfg)
	if r := d.SetBuild(build, true); !r.OK {
		t.Fatalf("lock %s: %+v", build, r)
	}
	return d
}

// firstSpendTick runs one lockstep run: a real Pacer on the fake d2d, the allocator on Pacer.Watch, and the acting
// goroutine sleeping 50 ms at a time with a different wall-clock jitter per run. It returns the virtual time of the
// first point spend.
func firstSpendTick(t *testing.T, class d2.Class, className, build string, jitter time.Duration) []time.Duration {
	t.Helper()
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
	p := &d2dinput.Pacer{C: c, Chunk: 5}
	t0 := p.Now()
	var spends []time.Duration
	d := allocLockstepDesk(t, class, className, build, func() time.Duration { return p.Now().Sub(t0) }, &spends)
	stop := runAutoAlloc(context.Background(), p, d, 3*time.Second)
	defer stop()
	for i := 0; i < 400 && len(spends) < 3; i++ {
		time.Sleep(jitter * time.Duration(i%3)) // wall time must not matter
		p.Sleep(50 * time.Millisecond)
	}
	if len(spends) == 0 {
		t.Fatalf("%s: no spend in 20 s of virtual time", build)
	}
	return spends
}

// Under lockstep the allocator runs on the pacer: the first spend lands at the same virtual tick in every run, whatever
// the wall clock does, for two builds (card lockstepalloc; the 3 s ticker landed at 4516, 8568, 4633 ...).
func TestAutoAllocLockstepSameTickTwoBuilds(t *testing.T) {
	for _, tc := range []struct {
		class     d2.Class
		className string
		build     string
	}{
		{d2.Sorceress, "Sorceress", "sorceress_normal30"},
		{d2.Paladin, "Paladin", "paladin-normal30-v2"},
	} {
		a := firstSpendTick(t, tc.class, tc.className, tc.build, 0)
		b := firstSpendTick(t, tc.class, tc.className, tc.build, 7*time.Millisecond)
		if len(a) != len(b) {
			t.Fatalf("%s: spends %v vs %v", tc.build, a, b)
		}
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("%s: spend %d at %v then %v", tc.build, i, a[i], b[i])
			}
		}
		if a[0] < 3*time.Second || a[0] > 3*time.Second+200*time.Millisecond {
			t.Errorf("%s: first spend at %v, want the first 3 s crossing", tc.build, a[0])
		}
		if gap := a[1] - a[0]; gap < 2800*time.Millisecond || gap > 3200*time.Millisecond {
			t.Errorf("%s: cadence %v, want 3 s of virtual time", tc.build, gap)
		}
	}
}

// fakeWall is a clock without Watch (the original game, live play) or whose Watch declines: the ticker path runs.
type fakeWall struct{}

func (fakeWall) Watch(time.Duration, func()) func() { return nil }

func TestAutoAllocWallClockKeepsTheTicker(t *testing.T) {
	for _, clk := range []any{nil, fakeWall{}} {
		var spends []time.Duration
		start := time.Now()
		var n atomic.Int32 // the allocator goroutine writes spends; the test only reads this counter
		d := allocLockstepDesk(t, d2.Sorceress, "Sorceress", "sorceress_normal30", func() time.Duration { n.Add(1); return time.Since(start) }, &spends)
		stop := runAutoAlloc(context.Background(), clk, d, 20*time.Millisecond)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			if n.Load() >= 2 {
				break
			}
		}
		stop()
		if n.Load() < 2 {
			t.Fatalf("clock %T: ticker spent %d", clk, n.Load())
		}
	}
}

// An unknown class or build is an error that names it, never a silent fallback to another build.
func TestAutoAllocUnknownBuildNamed(t *testing.T) {
	w := testAllocWire(t)
	_, err := w.next("no_such_build", "", &d2.Player{Class: d2.Sorceress, Level: 5, StatPoints: 5})
	if err == nil || !strings.Contains(err.Error(), "no_such_build") {
		t.Fatalf("err %v", err)
	}
}
