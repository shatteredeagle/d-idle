package bot

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/task"
)

// spRig is a character in town, in the game since the clock's start, ready for a save point.
func spRig(t *testing.T) (*rig, control) {
	t.Helper()
	g := newRig(t)
	g.r.d.Cycler = fakeCycler{g.w}
	g.w.set(func(w *world) { w.state, w.area, w.life, w.maxL = d2.StateInGame, 1, 100, 100 })
	g.observeAt(g.clock.Now()) // game entry
	g.w.set(func(w *world) { w.exp = 1000 })
	g.observeAt(g.clock.Now()) // something earned since: worth a save
	return g, control{gen: g.r.gen}
}

// menuObserver makes the menu leg of NewGame visible to the observer: fakeCycler holds it for 5 ms only, which a loaded
// machine can let pass unseen, and then the new entry is never noticed (savedExp stays stale).
type menuObserver struct {
	fakeCycler
	g *rig
}

func (m menuObserver) NewGame(ctx context.Context, d string) error {
	err := m.fakeCycler.NewGame(ctx, d)
	m.g.w.set(func(w *world) { w.state = d2.StateMenu })
	m.g.observeAt(m.g.clock.Now())
	m.g.w.set(func(w *world) { w.state = d2.StateInGame })
	return err
}

func spSnap(g *rig) *d2.Snapshot { s, _ := g.w.snapshot(); return s }

func TestSavePointDueAfterInterval(t *testing.T) {
	g, c := spRig(t)
	if ok, why := g.r.savePointDue(spSnap(g), c, g.clock.Now().Add(19*time.Minute)); ok || why != "too soon" {
		t.Fatalf("19 min: %v %q", ok, why)
	}
	if ok, why := g.r.savePointDue(spSnap(g), c, g.clock.Now().Add(21*time.Minute)); !ok {
		t.Fatalf("21 min: %q", why)
	}
}

func TestSavePointOffAndGuards(t *testing.T) {
	late := func(g *rig) time.Time { return g.clock.Now().Add(time.Hour) }
	cases := []struct {
		name, why string
		setup     func(g *rig)
	}{
		{"off", "off", func(g *rig) { g.e.Tune.Bot.SavePointMin = 0 }},
		{"field", "not in town", func(g *rig) { g.w.set(func(w *world) { w.area = 2 }) }},
		{"trip", "trip in progress", func(g *rig) { g.r.loop.trip = &trip{} }},
		{"low life", "low life", func(g *rig) { g.w.set(func(w *world) { w.life = 40 }) }},
		{"backoff", "backoff", func(g *rig) { g.r.loop.saveNext = late(g).Add(time.Minute) }},
		{"quest step", "mid quest step", func(g *rig) { g.r.loop.task.pseudo = map[string]int{"staff": 1} }},
		{"recent death", "recent death", func(g *rig) {
			g.r.obMu.Lock()
			g.r.ob.lastDeathAt = late(g).Add(-time.Minute)
			g.r.obMu.Unlock()
		}},
	}
	for _, tc := range cases {
		g, c := spRig(t)
		tc.setup(g)
		if tc.name == "quest step" {
			c.spec.camp = &task.Campaign{}
		}
		ok, why := g.r.savePointDue(spSnap(g), c, late(g))
		if ok || why != tc.why {
			t.Errorf("%s: due=%v why=%q, want %q", tc.name, ok, why, tc.why)
		}
	}
	g, c := spRig(t)
	g.r.loop.rec = &recovery{}
	if ok, why := g.r.savePointDue(spSnap(g), c, late(g)); ok || !strings.Contains(why, "death") {
		t.Errorf("recovery: %v %q", ok, why)
	}
	// an old death does not block
	g, c = spRig(t)
	g.r.obMu.Lock()
	g.r.ob.lastDeathAt = g.clock.Now().Add(-time.Hour)
	g.r.obMu.Unlock()
	if ok, why := g.r.savePointDue(spSnap(g), c, late(g)); !ok {
		t.Errorf("old death blocked: %q", why)
	}
}

func TestSavePointStepReentersAndIsPlanned(t *testing.T) {
	g, c := spRig(t)
	g.r.d.Cycler = menuObserver{fakeCycler{g.w}, g}
	g.clock.Sleep(25 * time.Minute)
	g.w.set(func(w *world) { w.exp = 5000 })
	if !g.r.savePointStep(context.Background(), spSnap(g), c) {
		t.Fatal("no save point")
	}
	if g.w.count("newgame") != 1 {
		t.Fatalf("log: %s", g.w.log())
	}
	g.observeAt(g.clock.Now()) // the observer sees the new entry
	g.r.obMu.Lock()
	games, planned, risk := g.r.ob.newGames, g.r.ob.plannedGames, g.r.ob.xpAtRiskLocked(nil)
	g.r.obMu.Unlock()
	if planned != 1 || games < 1 {
		t.Fatalf("games %d planned %d", games, planned)
	}
	if risk != 0 {
		t.Fatalf("xp at risk %d after the save point, want 0", risk)
	}
	if len(g.r.loop.reentries) != 0 {
		t.Fatal("a planned re-entry must not count toward the re-entry pause")
	}
	// just saved: not due again
	if ok, _ := g.r.savePointDue(spSnap(g), c, g.clock.Now().Add(time.Minute)); ok {
		t.Fatal("due again right after a save point")
	}
}

func TestSavePointFailureBacksOffWithoutLadder(t *testing.T) {
	g, c := spRig(t)
	g.r.d.Cycler = failCycler{}
	g.clock.Sleep(25 * time.Minute)
	if !g.r.savePointStep(context.Background(), spSnap(g), c) {
		t.Fatal("not attempted")
	}
	if g.r.loop.failures != 0 || g.r.loop.stuckStage != 0 {
		t.Fatalf("failsafe involved: failures %d stage %d", g.r.loop.failures, g.r.loop.stuckStage)
	}
	if ok, why := g.r.savePointDue(spSnap(g), c, g.clock.Now()); ok || why != "backoff" {
		t.Fatalf("%v %q", ok, why)
	}
}

type failCycler struct{}

func (failCycler) EnterGame(context.Context, string) error { return errBoom }
func (failCycler) NewGame(context.Context, string) error   { return errBoom }

// Gate 2 seed 13: the save point ran before the town chores. A due trip must start first; the save point only runs
// once the trip is done.
func TestSavePointWaitsForTownChores(t *testing.T) {
	g, c := spRig(t)
	g.r.d.Cycler = menuObserver{fakeCycler{g.w}, g}
	g.clock.Sleep(25 * time.Minute)
	g.r.poll()
	s := g.r.latest()
	c.goal = &goals.Goal{Type: goals.ReachLevel}
	c.spec = goalSpec{kind: goals.ReachLevel, level: 17}
	g.r.loop.forceTrip = true
	g.r.runGoal(context.Background(), s, c)
	if g.w.count("newgame") != 0 {
		t.Fatalf("save point preempted the town chores: %s", g.w.log())
	}
	if g.r.loop.trip == nil && !strings.Contains(g.w.log(), "chores") {
		t.Fatalf("no town trip started: %s", g.w.log())
	}
}

// Gate 2 seed 13: a game that earns nothing is not saved again and again (789 save points, seconds apart in wall time
// because pauses and waits advance the virtual clock).
func TestSavePointNothingEarnedIsNotDue(t *testing.T) {
	g, c := spRig(t)
	g.r.obMu.Lock()
	g.r.ob.savedExp = g.r.ob.exp // as right after a re-entry
	g.r.obMu.Unlock()
	if ok, why := g.r.savePointDue(spSnap(g), c, g.clock.Now().Add(time.Hour)); ok || why != "nothing to save" {
		t.Fatalf("%v %q", ok, why)
	}
}

// Any other game entry (recycle, farm NewGame, fresh-game leveling, crash re-entry) is a save too: the timer restarts.
func TestOtherGameEntriesCountAsSavePoints(t *testing.T) {
	g, c := spRig(t)
	g.clock.Sleep(30 * time.Minute)
	g.w.set(func(w *world) { w.state = d2.StateMenu })
	g.observeAt(g.clock.Now())
	g.w.set(func(w *world) { w.state = d2.StateInGame })
	g.observeAt(g.clock.Now())
	if ok, why := g.r.savePointDue(spSnap(g), c, g.clock.Now().Add(time.Minute)); ok || why != "too soon" {
		t.Fatalf("%v %q", ok, why)
	}
}

// A full disk turns the planned save point off: the game writes the character file in place and a save without
// space can truncate it (incident 2026-11-28). Same rule for every build.
func TestSavePointRefusedOnLowDisk(t *testing.T) {
	late := func(g *rig) time.Time { return g.clock.Now().Add(time.Hour) }
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, c := spRig(t)
		g.w.set(func(w *world) { w.class = class })
		low := true
		g.r.d.DiskLow = func() bool { return low }
		if ok, why := g.r.savePointDue(spSnap(g), c, late(g)); ok || why != "disk low" {
			t.Fatalf("class %v: ok=%t why=%q", class, ok, why)
		}
		low = false
		if ok, why := g.r.savePointDue(spSnap(g), c, late(g)); !ok {
			t.Fatalf("class %v: space is back, still refused: %s", class, why)
		}
	}
}

func addCorpse(g *rig, c control) {
	g.r.obMu.Lock()
	g.r.dlog.add(DeathRecord{Time: g.clock.Now(), Area: 2, CorpseValue: 5000})
	g.r.obMu.Unlock()
}

// Defect X1: no planned relaunch while a worthwhile corpse is unretrieved, for two classes. On by default (no knob).
func TestSavePointCorpseGuard(t *testing.T) {
	for _, class := range []d2.Class{0, 1} {
		g, c := spRig(t)
		g.w.set(func(w *world) { w.class = class })
		late := g.clock.Now().Add(time.Hour)
		addCorpse(g, c)
		if ok, why := g.r.savePointDue(spSnap(g), c, late); ok || why != "corpse not retrieved" {
			t.Errorf("class %d unretrieved: %v %q", class, ok, why)
		}
		g.r.corpseTown.set(late, 3)
		if ok, why := g.r.savePointDue(spSnap(g), c, late); ok || why != "corpse pending in town" {
			t.Errorf("class %d pending in town: %v %q", class, ok, why)
		}
		g.r.corpseTown.clear()
		g.r.obMu.Lock()
		g.r.dlog.Records[0].Retrieved = true
		g.r.obMu.Unlock()
		if ok, why := g.r.savePointDue(spSnap(g), c, late); !ok {
			t.Errorf("class %d retrieved corpse still blocks: %q", class, why)
		}
	}
}

func TestSavePointInPlaceSavesWithoutRelaunch(t *testing.T) {
	for _, class := range []d2.Class{0, 1} {
		g, c := spRig(t)
		g.w.set(func(w *world) { w.class = class })
		sv := &fakeSaver{}
		g.r.d.Saver = sv
		g.e.Tune.Bot.SavePointInPlace = 1
		g.clock.Sleep(25 * time.Minute)
		g.w.set(func(w *world) { w.exp = 5000 })
		g.observeAt(g.clock.Now())
		addCorpse(g, c) // a corpse does not matter without a restart
		if !g.r.savePointStep(context.Background(), spSnap(g), c) {
			t.Fatal("no save point")
		}
		if sv.calls != 1 || g.w.count("newgame") != 0 {
			t.Fatalf("saves %d, log %s", sv.calls, g.w.log())
		}
		g.r.obMu.Lock()
		risk, planned, in := g.r.ob.xpAtRiskLocked(nil), g.r.ob.plannedGames, g.r.ob.savesInPlace
		g.r.obMu.Unlock()
		if risk != 0 || planned != 0 || in != 1 {
			t.Fatalf("risk %d planned %d inPlace %d", risk, planned, in)
		}
		if ok, _ := g.r.savePointDue(spSnap(g), c, g.clock.Now().Add(time.Minute)); ok {
			t.Fatal("due again right after the save")
		}
	}
}

func TestSavePointInPlaceFailureAndFallback(t *testing.T) {
	g, c := spRig(t)
	g.e.Tune.Bot.SavePointInPlace = 1
	g.r.d.Saver = &fakeSaver{err: context.DeadlineExceeded}
	g.clock.Sleep(25 * time.Minute)
	if !g.r.savePointStep(context.Background(), spSnap(g), c) || g.w.count("newgame") != 0 {
		t.Fatalf("failed save must back off, not relaunch: %s", g.w.log())
	}
	if ok, why := g.r.savePointDue(spSnap(g), c, g.clock.Now()); ok || why != "backoff" {
		t.Fatalf("%v %q", ok, why)
	}
	// knob on but no saver (game.exe): the relaunch path runs
	g, c = spRig(t)
	g.e.Tune.Bot.SavePointInPlace = 1
	g.r.d.Cycler = menuObserver{fakeCycler{g.w}, g}
	g.clock.Sleep(25 * time.Minute)
	g.w.set(func(w *world) { w.exp = 5000 })
	if !g.r.savePointStep(context.Background(), spSnap(g), c) || g.w.count("newgame") != 1 {
		t.Fatalf("no saver: %s", g.w.log())
	}
}

// The deferral reason is logged once per change, never per tick, for two classes.
func TestSavePointDeferralLoggedOncePerReason(t *testing.T) {
	for _, class := range []d2.Class{0, 1} {
		g, c := spRig(t)
		g.w.set(func(w *world) { w.class = class })
		buf := &bytes.Buffer{}
		g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
		ctx := context.Background()
		g.clock.Sleep(time.Hour)
		addCorpse(g, c)
		for i := 0; i < 5; i++ {
			if g.r.savePointStep(ctx, spSnap(g), c) {
				t.Fatalf("class %d: save point ran with a corpse out", class)
			}
			g.clock.Sleep(time.Second)
		}
		if n := strings.Count(buf.String(), "save point: deferred\" reason=\"corpse not retrieved\""); n != 1 {
			t.Fatalf("class %d: %d lines for a steady reason, want 1:\n%s", class, n, buf.String())
		}
		g.r.corpseTown.set(g.clock.Now(), 3)
		g.r.savePointStep(ctx, spSnap(g), c)
		g.r.savePointStep(ctx, spSnap(g), c)
		if n := strings.Count(buf.String(), "save point: deferred"); n != 2 {
			t.Fatalf("class %d: %d lines after a reason change, want 2:\n%s", class, n, buf.String())
		}
	}
}

// Card savepointnewgame: a backend that cannot start a fresh game gets no relaunch save point (no failing NewGame every
// retry); one deferral line per reason, and the in-place save still works. Two classes, can and cannot.
func TestSavePointNotRelaunchedWhenBackendCannotRestart(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, c := spRig(t)
		g.w.set(func(w *world) { w.class = class })
		buf := &bytes.Buffer{}
		g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
		g.r.d.Cycler = noRestartCycler{fakeCycler{g.w}}
		g.clock.Sleep(25 * time.Minute)
		for i := 0; i < 4; i++ {
			if g.r.savePointStep(context.Background(), spSnap(g), c) {
				t.Fatalf("class %d: relaunch save point ran: %s", class, g.w.log())
			}
			g.clock.Sleep(time.Second)
		}
		if g.w.count("newgame") != 0 || strings.Contains(buf.String(), "trying again later") {
			t.Fatalf("class %d: NewGame attempted:\n%s", class, buf.String())
		}
		if n := strings.Count(buf.String(), "save point: deferred\" reason=\"backend cannot restart\""); n != 1 {
			t.Fatalf("class %d: %d deferral lines, want 1:\n%s", class, n, buf.String())
		}
		// in place: the saver still runs
		g.e.Tune.Bot.SavePointInPlace = 1
		g.r.d.Saver = &fakeSaver{}
		if !g.r.savePointStep(context.Background(), spSnap(g), c) || g.r.ob.savesInPlace != 1 {
			t.Fatalf("class %d: in-place save did not run", class)
		}
		// a backend that can restart still relaunches
		g, c = spRig(t)
		g.w.set(func(w *world) { w.class = class })
		g.r.d.Cycler = menuObserver{fakeCycler{g.w}, g}
		g.clock.Sleep(25 * time.Minute)
		if !g.r.savePointStep(context.Background(), spSnap(g), c) || g.w.count("newgame") != 1 {
			t.Fatalf("class %d: capable backend did not relaunch: %s", class, g.w.log())
		}
	}
}
