package main

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"testing"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/town"
)

type fakeStageTown struct {
	calls    []string
	plan     bot.ChorePlan
	choreErr error
	backErr  error
	walkErr  error
	level    int
}

func (f *fakeStageTown) ToTown(context.Context) error { f.calls = append(f.calls, "town"); return nil }
func (f *fakeStageTown) Chores(_ context.Context, p bot.ChorePlan) (bot.ChoreReport, error) {
	f.calls, f.plan = append(f.calls, "chores"), p
	return bot.ChoreReport{}, f.choreErr
}
func (f *fakeStageTown) BackToField(_ context.Context, l int) error {
	f.calls, f.level = append(f.calls, "back"), l
	return f.backErr
}

func (f *fakeStageTown) WalkToField(_ context.Context, l int) error {
	f.calls, f.level = append(f.calls, "walk"), l
	return f.walkErr
}

func newKit(tw *fakeStageTown, area, anti int, casts *int, castErr error) *stageKit {
	return &stageKit{
		cast: func(context.Context) error { *casts++; return castErr },
		town: tw,
		here: func() (int, int, error) { return area, anti, nil },
	}
}

func newE() *env.Env {
	return &env.Env{Log: slog.New(slog.DiscardHandler), Tune: func() *env.Tuning { t := env.DefaultTuning(); return &t }()}
}

// A game without a kit (or without a cast) gets plain actions: no Stager, so the encounter rows stay inert.
func TestBossRunnerHasStagerOnlyWithKit(t *testing.T) {
	if _, ok := newBossRunner(&bossGame{}).A.(boss.Stager); ok {
		t.Fatal("no kit: the actions must not be a Stager")
	}
	tw := &fakeStageTown{}
	n := 0
	g := &bossGame{stage: newKit(tw, 37, 2, &n, nil)}
	r := newBossRunner(g)
	if _, ok := r.A.(boss.Stager); !ok {
		t.Fatal("kit: the actions must be a Stager")
	}
	if _, ok := r.A.(boss.FightTuner); !ok {
		t.Fatal("the staged actions must keep the FightTuner")
	}
	g2 := &bossGame{stage: &stageKit{town: tw}} // no cast
	if _, ok := newBossRunner(g2).A.(boss.Stager); ok {
		t.Fatal("kit without a cast must not be a Stager")
	}
}

// The trip heals and refills in town, refills antidotes to the number held at the pull, and returns to the level the
// portal was cast in. Same for a Paladin-shaped and a Sorceress-shaped kit (the kit is data from the hero's own belt).
func TestStagedTripOrderAndKit(t *testing.T) {
	for _, anti := range []int{2, 4} {
		tw := &fakeStageTown{}
		n := 0
		a := stagedActs{bossActs{&bossGame{e: newE()}}, newKit(tw, 37, anti, &n, nil)}
		if err := a.PortalTrip(context.Background()); err == nil {
			t.Fatal("a trip before OpenPortal must fail")
		}
		if err := a.OpenPortal(context.Background()); err != nil || n != 1 {
			t.Fatalf("open: %v casts %d", err, n)
		}
		if err := a.PortalTrip(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(tw.calls, []string{"town", "chores", "back"}) || tw.level != 37 {
			t.Fatalf("calls %v level %d", tw.calls, tw.level)
		}
		if !tw.plan.Heal || !tw.plan.Potions || tw.plan.Antidotes != anti || tw.plan.Repair || tw.plan.Sell || tw.plan.Stash {
			t.Fatalf("plan %+v", tw.plan)
		}
	}
}

func TestStagedTripFailures(t *testing.T) {
	ctx := context.Background()
	tw := &fakeStageTown{choreErr: errors.New("shop closed")}
	n := 0
	a := stagedActs{bossActs{&bossGame{e: newE()}}, newKit(tw, 37, 1, &n, nil)}
	_ = a.OpenPortal(ctx)
	if err := a.PortalTrip(ctx); err != nil || tw.calls[len(tw.calls)-1] != "back" {
		t.Fatalf("a failed chore still returns: %v %v", err, tw.calls)
	}
	tw.backErr = errors.New("portal gone")
	if err := a.PortalTrip(ctx); !errors.Is(err, tw.backErr) {
		t.Fatalf("way back error: %v", err)
	}
	// a cast that fails leaves nothing opened: the runner keeps today's fight
	b := stagedActs{bossActs{&bossGame{e: newE()}}, newKit(&fakeStageTown{}, 37, 1, &n, errors.New("no scroll"))}
	if err := b.OpenPortal(ctx); err == nil {
		t.Fatal("cast error must surface")
	}
	if err := b.PortalTrip(ctx); err == nil {
		t.Fatal("no portal, no trip")
	}
}

// BossSurvival hands the row's chicken line to the fighter for the run and clears it after; the shared knob is never written.
func TestBossSurvivalLeavesTheChickenKnobAlone(t *testing.T) {
	e := newE()
	base := e.Tune.Combat.ChickenPct
	a := bossActs{&bossGame{e: e}}
	restore := a.BossSurvival(10, 0)
	if e.Tune.Combat.ChickenPct != base {
		t.Fatalf("knob written: %d want %d", e.Tune.Combat.ChickenPct, base)
	}
	restore()
	if e.Tune.Combat.ChickenPct != base {
		t.Fatalf("after %d want %d", e.Tune.Combat.ChickenPct, base)
	}
}

// The stage kit no longer follows the knob: boss.retreat 0 keeps the kit and the rows decide (onByDefault, Paladin only),
// 1 forces every enabled row on (internal/boss TestRetreatOnByDefaultPaladinOnly).
func TestStageKitIndependentOfRetreatKnob(t *testing.T) {
	tw := &fakeStageTown{}
	n := 0
	e := newE()
	g := &bossGame{e: e, stage: newKit(tw, 37, 2, &n, nil)}
	for _, v := range []int{0, 1} {
		e.Tune.Boss.Retreat = v
		if g.stageKitOf() == nil {
			t.Fatalf("boss.retreat %d: the stage kit must be there", v)
		}
	}
}

// portalstale: a stale standing portal on the way back ends in one walk, not a failed trip (two levels, two acts).
func TestStagedTripStalePortalWalks(t *testing.T) {
	for _, level := range []int{37, 2} {
		tw := &fakeStageTown{backErr: town.ErrPortalStale}
		n := 0
		a := stagedActs{bossActs{&bossGame{e: newE()}}, newKit(tw, level, 1, &n, nil)}
		_ = a.OpenPortal(context.Background())
		if err := a.PortalTrip(context.Background()); err != nil || tw.calls[len(tw.calls)-1] != "walk" || tw.level != level {
			t.Fatalf("level %d: err %v calls %v level %d", level, err, tw.calls, tw.level)
		}
		tw.walkErr = errors.New("no way")
		if err := a.PortalTrip(context.Background()); !errors.Is(err, tw.walkErr) {
			t.Fatalf("level %d: walk failure must surface: %v", level, err)
		}
	}
}
