package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/d2denv"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/launch"
	"d2lod-bot/internal/town"
)

type stalledC struct{ frame int }

func (s *stalledC) Clock(context.Context) (d2dctl.ClockInfo, error) {
	return d2dctl.ClockInfo{}, errors.New("no clock verb")
}
func (s *stalledC) Info(context.Context) (d2dctl.Info, error) {
	return d2dctl.Info{Frame: s.frame}, nil
}

// A d2d that answers ping but whose frame counter stopped is a hang for the monitor (failsafe ladder), not "alive".
func TestD2DHealthStalledBeatIsHung(t *testing.T) {
	c := d2dctl.New("/nonexistent", d2dctl.Options{})
	p := &d2denv.Proc{C: c}
	sc := &stalledC{frame: 10}
	mon := d2dHealth(p, &d2denv.Beat{C: sc}, func() bool { return false }, nil, slog.Default())
	// the process probe needs a live channel: replace it, the heartbeat is what is under test
	mon.P.Alive = func() (int, bool) { return 1, true }
	t0 := time.Now()
	if ev := mon.Step(t0); ev != launch.EventUp {
		t.Fatalf("first step: %v", ev)
	}
	sc.frame = 11
	if ev := mon.Step(t0.Add(time.Second)); ev != launch.EventNone {
		t.Fatalf("advancing frames: %v", ev)
	}
	if ev := mon.Step(t0.Add(time.Minute)); ev != launch.EventNone {
		t.Fatalf("stalled less than HangAfter: %v", ev)
	}
	if ev := mon.Step(t0.Add(time.Second + mon.HangAfter + time.Second)); ev != launch.EventHung {
		t.Fatalf("stalled beat must be a hang: %v", ev)
	}
}

func TestOwnerMarker(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "d2d-i1.sock")
	if ownedSocket(sock) {
		t.Fatal("unmarked socket reported as owned")
	}
	markOwned(sock, 123)
	if !ownedSocket(sock) {
		t.Fatal("marker not written")
	}
	os.Remove(ownerFile(sock))
	if ownedSocket(sock) {
		t.Fatal("marker not removed")
	}
}

// Managed mode never quits (--clean-start) or drives a d2d it did not start: a stranger's socket is refused.
func TestManagedRefusesStrangerSocket(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "stranger.sock")
	srv, err := fake.New(sock, fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	for _, clean := range []bool{false, true} {
		o := options{managed: true, cleanStart: clean, data: dir, instance: "x", d2d: d2dOptions{backend: "d2d", sock: sock, bin: "/bin/false", class: 1}}
		err := runD2D(context.Background(), o, slog.New(slog.DiscardHandler))
		if err == nil {
			t.Fatalf("cleanStart=%v: stranger socket accepted", clean)
		} else {
			t.Logf("cleanStart=%v: %v", clean, err)
		}
		if srv.Quit() {
			t.Fatal("a d2d this bot did not start was quit")
		}
	}
}

// The stack's hookups, one by one, over the fake d2d.
func TestBuildD2DStackHookups(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "d.sock")
	srv, err := fake.New(sock, fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	db, err := data.Load(synthTables(t))
	if err != nil {
		t.Fatal(err)
	}
	tune := env.DefaultTuning()
	be, err := d2denv.Build(context.Background(), d2denv.Config{ID: "t", Log: slog.New(slog.DiscardHandler), Tune: &tune, Data: db, Sock: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer be.Close()
	nv := be.Navigator()
	st := buildD2DStack(context.Background(), options{char: "Fake"}, be, nv, db, bot.Config{}, &runnerRef{}, slog.New(slog.DiscardHandler))
	switch {
	case st.task == nil || st.task.ClaimMerc == nil || st.task.Boss == nil || st.task.Farm == nil || st.task.Dialog == nil:
		t.Errorf("task deps incomplete: %+v", st.task)
	case st.leveler == nil || st.gear == nil || st.quester == nil:
		t.Error("leveler, gear and quester must be wired")
	case st.rig.Fighter.Leave == nil:
		t.Error("combat Leave hook missing")
	case nv.Yield == nil || nv.Escape == nil:
		t.Error("nav hooks (Yield, Escape) missing")
	case st.prepare == nil:
		t.Error("prepare missing")
	}
	if st.rig.Fighter.Portal == nil {
		t.Error("d2d portal hook missing (the default needs the inventory flag d2d does not report)")
	} else if err := st.rig.Fighter.Portal(context.Background()); err == nil {
		t.Error("portal cast without a scroll in the pack must fail")
	}
	f, tn, _ := be.Behaviors(st.seams(), nv)
	if _, ok := f.(fighterAdapter); !ok {
		t.Errorf("fighter seam is %T", f)
	}
	if _, ok := tn.(d2dTown); !ok {
		t.Errorf("town seam is %T", tn)
	}
	// merc wrapper goes around it when the knob is on
	tune.Merc.Enabled = 1
	s := st.seams()
	installMercSeam(&s)
	if _, tn, _ = be.Behaviors(s, nv); tn == nil {
		t.Fatal("no town")
	} else if _, ok := tn.(d2dTown); ok {
		t.Error("merc knob on must wrap the town seam")
	}
}

// A missed ping (a long lockstep step on a loaded box) is not an exit; only a silence longer than the grace is.
func TestD2DHealthToleratesMissedPings(t *testing.T) {
	p := &d2denv.Proc{C: d2dctl.New("/nonexistent", d2dctl.Options{})}
	ok := true
	mon := d2dHealthWith(p, &d2denv.Beat{C: &stalledC{}}, nil, nil, func(context.Context) bool { return ok }, 100*time.Millisecond, slog.Default())
	if _, up := mon.P.Alive(); !up {
		t.Fatal("answering d2d reported gone")
	}
	ok = false
	if _, up := mon.P.Alive(); !up {
		t.Fatal("one missed ping must not be an exit")
	}
	time.Sleep(150 * time.Millisecond)
	if _, up := mon.P.Alive(); up {
		t.Fatal("silence beyond the grace must be an exit")
	}
}

// Under lockstep a flat game counter is not a hang (the bot drives the clock): the heartbeat keeps moving.
func TestD2DHealthLockstepNeverHangs(t *testing.T) {
	p := &d2denv.Proc{C: d2dctl.New("/nonexistent", d2dctl.Options{})}
	mon := d2dHealth(p, &d2denv.Beat{C: &stalledC{frame: 10}}, func() bool { return true }, nil, slog.Default())
	mon.P.Alive = func() (int, bool) { return 1, true }
	t0 := time.Now()
	mon.Step(t0)
	for i := 1; i <= 5; i++ {
		time.Sleep(time.Millisecond)
		if ev := mon.Step(t0.Add(time.Duration(i) * time.Minute)); ev != launch.EventNone {
			t.Fatalf("step %d: %v", i, ev)
		}
	}
}

func TestLateEmitForwardsAfterBind(t *testing.T) {
	var l lateEmit
	l.send(goals.Event{Type: goals.EvKill}) // before bind: dropped, no panic
	var got []goals.EventType
	l.bind(func(ev goals.Event) { got = append(got, ev.Type) })
	l.send(goals.Event{Type: goals.EvKill})
	if len(got) != 1 || got[0] != goals.EvKill {
		t.Fatalf("got %v", got)
	}
}

func TestD2DHealthRecentStepIsProofOfLife(t *testing.T) {
	p := &d2denv.Proc{}
	step := time.Now()
	mon := d2dHealthWith(p, &d2denv.Beat{C: &stalledC{}}, nil, func() time.Time { return step }, func(context.Context) bool { return false }, 100*time.Millisecond, slog.Default())
	step = time.Now()
	if _, ok := mon.P.Alive(); !ok {
		t.Fatal("a step that just finished must count as alive while pings starve")
	}
}

// g2g: tp was 0 on every minute line because townAdapter (and so d2dTown) did not implement bot.TPDiag, so the
// merc wrapper's forward found nothing. Every Townsman the d2d path can hand the runner must be a TPDiag.
func TestD2DTownChainIsTPDiag(t *testing.T) {
	ta := townAdapter{t: &town.Town{}}
	chain := map[string]bot.Townsman{
		"adapter":       ta,
		"d2dTown":       d2dTown{townAdapter: ta},
		"mercOverD2D":   &mercTown{Townsman: d2dTown{townAdapter: ta}},
		"mercOverPlain": &mercTown{Townsman: ta},
	}
	for name, tn := range chain {
		d, ok := tn.(bot.TPDiag)
		if !ok {
			t.Errorf("%s (%T) hides bot.TPDiag", name, tn)
			continue
		}
		if d.TPCount(nil) != 0 || d.TakeTPBought() != 0 {
			t.Errorf("%s: empty town must read 0", name)
		}
	}
}

// The cancelled-cast flag must reach the runner through the merc wrapper and the d2d wrapper (bot/portalretry.go reads it
// through an optional interface; a wrapper that hides it turns the retry off silently).
func TestPortalCancelledFlagForwards(t *testing.T) {
	ta := townAdapter{t: &town.Town{}}
	for name, tw := range map[string]interface{ TakePortalCancelled() bool }{
		"townAdapter": ta, "d2dTown": d2dTown{townAdapter: ta}, "mercOverD2D": &mercTown{Townsman: d2dTown{townAdapter: ta}},
	} {
		if tw.TakePortalCancelled() {
			t.Errorf("%s: flag set before any cancel", name)
		}
		ta.t.NoteCastCancelled()
		if !tw.TakePortalCancelled() || tw.TakePortalCancelled() {
			t.Errorf("%s: want the flag once, then cleared", name)
		}
	}
}

// portalclick: a hero that is dead (PlrMode 0 or 17) gets no click and no retry; before, the click went to a corpse
// and the three tries logged "the click was dropped". Two builds: the death mode differs and so does the item class.
func TestD2DPortalDeadPlayerNoRetry(t *testing.T) {
	for _, tc := range []struct {
		build string
		mode  int
	}{{"sorceress", 0}, {"paladin", 17}} {
		t.Run(tc.build, func(t *testing.T) {
			w, _, run := newPortalWorld(7)
			w.mode = tc.mode
			err := run(t.Context())
			if !errors.Is(err, errPlayerDead) {
				t.Fatalf("err %v, want errPlayerDead", err)
			}
			if len(w.clicks) != 0 {
				t.Fatalf("clicks %v, want none on a dead player", w.clicks)
			}
		})
	}
}

// The hero dies during the click: the diagnostic sees a death mode and the loop does not try again.
func TestD2DPortalDiesAfterClickNoRetry(t *testing.T) {
	for _, mode := range []int{0, 17} {
		w, _, run := newPortalWorld(7)
		w.onClick = func(w *portalWorld, _ uint32) { w.mode = mode }
		err := run(t.Context())
		if !errors.Is(err, errPlayerDead) {
			t.Fatalf("mode %d: err %v, want errPlayerDead", mode, err)
		}
		if len(w.clicks) != 1 {
			t.Fatalf("mode %d: clicks %v, want exactly one", mode, w.clicks)
		}
	}
}

// bossrun-cancel-race: the guard's trip-due cancel in the tick of the boss runner's own portal cast no longer kills the
// click. Any other cause (a drink, stop) still does, so the cut-cast retry (bot/portalretry.go) is unchanged.
func TestD2DPortalTripDueCancelStillClicks(t *testing.T) {
	tripDue := errors.New(tripDueText)
	for _, build := range []string{"sorceress", "paladin"} { // the click path is class-free; the second pass reads another hero's pack
		t.Run(build, func(t *testing.T) {
			w, _, run := newPortalWorld(7)
			ctx, cancel := context.WithCancelCause(t.Context())
			cancel(tripDue) // same tick: dead before the first look
			tctx, release := tripTolerant(ctx)
			defer release()
			if err := run(tctx); err != nil {
				t.Fatalf("err %v, want the click to complete", err)
			}
			if len(w.clicks) != 1 {
				t.Fatalf("clicks %v, want one", w.clicks)
			}
		})
	}
}

func TestD2DPortalTripDueMidCastStillClicks(t *testing.T) {
	w, _, run := newPortalWorld(7)
	ctx, cancel := context.WithCancelCause(t.Context())
	w.onClick = func(w *portalWorld, id uint32) {
		cancel(errors.New(tripDueText)) // the guard fires right after the click
		w.spend(id)
		w.portal = true
	}
	tctx, release := tripTolerant(ctx)
	defer release()
	if err := run(tctx); err != nil {
		t.Fatalf("err %v, want the portal to be seen", err)
	}
}

func TestD2DPortalOtherCancelsStillStop(t *testing.T) {
	for _, cause := range []string{"bot: stop requested", "bot: character died"} {
		w, _, run := newPortalWorld(7)
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(errors.New(cause))
		tctx, release := tripTolerant(ctx)
		err := run(tctx)
		release()
		if err == nil || len(w.clicks) != 0 {
			t.Fatalf("%s: err %v clicks %v, want a cancel and no click", cause, err, w.clicks)
		}
	}
	// a cancel that lands mid-call is passed on too
	w, _, run := newPortalWorld(7)
	ctx, cancel := context.WithCancelCause(t.Context())
	tctx, release := tripTolerant(ctx)
	defer release()
	w.onClick = func(w *portalWorld, id uint32) { cancel(errors.New("bot: stop requested")); <-tctx.Done(); w.spend(id) }
	if err := run(tctx); err == nil || !strings.Contains(err.Error(), "cut after the click") {
		t.Fatalf("err %v, want portalCut", err)
	}
}

// classWorld stamps a class on the player of the scripted portal world. The portal verb never reads the class (the
// busy-mode logic is class-free); the fixture only proves that.
type classWorld struct {
	*portalWorld
	class d2.Class
}

func (c classWorld) Snapshot() (*d2.Snapshot, error) {
	s, err := c.portalWorld.Snapshot()
	s.Player.Class = c.class
	return s, err
}

// bot.portalNoWait: 0 is today's busy wait then errPortalBusy, 1 clicks in a busy mode, a dead player still refuses.
func TestD2DPortalNoWaitKnob(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		for _, mode := range []int{4, 7, 10} { // get hit, attack, cast
			t.Run(fmt.Sprintf("%v/mode%d", class, mode), func(t *testing.T) {
				// knob 0: waits the full portalIdleWait on the fake clock, never clicks
				w, _, run := newPortalWorld(7)
				w.mode = mode
				start := w.now
				if err := run(t.Context()); !errors.Is(err, errPortalBusy) || len(w.clicks) != 0 || w.now.Sub(start) < portalIdleWait {
					t.Fatalf("knob 0: err %v clicks %v waited %v, want errPortalBusy after %v", err, w.clicks, w.now.Sub(start), portalIdleWait)
				}
				// knob 1: clicks at once while still busy
				w, e, _ := newPortalWorld(7)
				e.Tune = &env.Tuning{}
				e.Tune.Bot.PortalNoWait = 1
				w.mode = mode
				cw := classWorld{w, class}
				e.Read = cw
				itemAt := func(_ context.Context, id int) (int, int, error) { w.itemID = uint32(id); return 10, 10, nil }
				cat := combat.MapCatalog{Items: map[int]combat.ItemClass{1: {Portal: true}}}
				var modeAtClick int
				w.onClick = func(w *portalWorld, id uint32) { modeAtClick = w.mode; w.spend(id); w.portal = true }
				if err := d2dPortalWith(e, itemAt, cat)(t.Context()); err != nil {
					t.Fatal(err)
				}
				if len(w.clicks) != 1 || modeAtClick != mode {
					t.Fatalf("knob 1: clicks %v mode at click %d, want one click in mode %d", w.clicks, modeAtClick, mode)
				}
			})
		}
		t.Run(fmt.Sprintf("%v/dead", class), func(t *testing.T) {
			w, e, _ := newPortalWorld(7)
			e.Tune = &env.Tuning{}
			e.Tune.Bot.PortalNoWait = 1
			w.mode = 0 // death
			e.Read = classWorld{w, class}
			itemAt := func(_ context.Context, id int) (int, int, error) { return 10, 10, nil }
			cat := combat.MapCatalog{Items: map[int]combat.ItemClass{1: {Portal: true}}}
			if err := d2dPortalWith(e, itemAt, cat)(t.Context()); !errors.Is(err, errPlayerDead) || len(w.clicks) != 0 {
				t.Fatalf("err %v clicks %v, want errPlayerDead and no click", err, w.clicks)
			}
		})
	}
}
