package main

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/points"
)

func TestPlanSwitchKnobDefaultsOff(t *testing.T) {
	tn := env.DefaultTuning()
	if planSwitchOn(&env.Env{Tune: &tn}) || planSwitchOn(nil) {
		t.Fatal("respec.planSwitch must default to 0")
	}
	tn.Respec.PlanSwitch = 1
	if !planSwitchOn(&env.Env{Tune: &tn}) {
		t.Fatal("knob 1 not read")
	}
}

// A build without a respec row still gets the chore for the player's switch, with the plan's own steps closed unless respec.driver is on.
func TestPlanSwitchWiresBuildsWithoutARow(t *testing.T) {
	st := respecTestStore(t, "paladin-normal30")
	d := buildRespecDepsFor(st, respecTestLoad, respecTestToken, notLiveAkara{}, true, false)
	if d == nil || !d.NoPlanSteps {
		t.Fatalf("deps %+v", d)
	}
	if d := buildRespecDepsFor(st, respecTestLoad, respecTestToken, notLiveAkara{}, true, true); d == nil || d.NoPlanSteps {
		t.Fatalf("driver on: %+v", d)
	}
	if d := buildRespecDepsFor(st, respecTestLoad, respecTestToken, notLiveAkara{}, false, true); d != nil {
		t.Fatalf("no knob must stay nil: %+v", d)
	}
}

func TestPlanSwitchHooksReadTheTokenAndKeepGoldClosed(t *testing.T) {
	h := planSwitchHooks(func(diff int) (d2.RespecToken, error) {
		if diff == 1 {
			return d2.TokenUsed, nil
		}
		return d2.TokenOpen, errors.New("read failed")
	}, func() bool { return true }, false)
	var _ *points.SwitchHooks = h
	if h.Token(1) != d2.TokenUsed || h.Token(0) != d2.TokenUnknown || h.GoldReady || !h.Measured() {
		t.Fatalf("hooks %+v", h)
	}
}

func TestGoldRespecReadyNeedsBothCaps(t *testing.T) {
	for _, c := range []struct {
		caps []string
		want bool
	}{
		{nil, false},
		{[]string{"vault.paygold"}, false},
		{[]string{"hero.respecgold"}, false},
		{[]string{"hero.respec", "vault.paygold"}, false}, // the free-token verb is not the gold one
		{[]string{"vault.paygold", "hero.respecgold"}, true},
	} {
		if got := goldRespecReady(c.caps); got != c.want {
			t.Errorf("%v: %v", c.caps, got)
		}
	}
	h := planSwitchHooks(func(int) (d2.RespecToken, error) { return d2.TokenUsed, nil }, func() bool { return false }, true)
	if !h.GoldReady {
		t.Fatal("goldReady not carried")
	}
}

// The adapter pays the stash first, then resets; without the verb it fails typed and pays nothing.
func TestAkaraGoldPayThenResetAndNotWired(t *testing.T) {
	ctx := context.Background()
	pay := &d2dctl.PayFake{Stash: 50000}
	reset := &d2dctl.RespecGoldFake{Paid: map[string]bool{}, Pts: d2dctl.RespecPoints{Str: 40, SkillLevels: 9}, Base: d2dctl.RespecPoints{Str: 30}}
	ak := &akaraD2D{Payer: &paidMirror{PayFake: pay, paid: reset.Paid}, GoldVerb: reset}
	if err := ak.PayGold(ctx, 3000, "o1"); err != nil {
		t.Fatal(err)
	}
	rb, err := ak.GoldReset(ctx, "o1")
	if err != nil || rb.SkillPts != 9 || rb.StatPts != 10 || !rb.SkillsZero || pay.Stash != 47000 {
		t.Fatalf("%+v %v stash %d", rb, err, pay.Stash)
	}
	if _, err := ak.GoldReset(ctx, "o2"); !errors.Is(err, d2dctl.ErrRespecGoldNotPaid) { // never paid: the fork refuses
		t.Fatal(err)
	}
	bare := &akaraD2D{}
	if err := bare.PayGold(ctx, 3000, "o3"); !errors.Is(err, bot.ErrRespecGoldNotWired) {
		t.Fatal(err)
	}
	if _, err := bare.GoldReset(ctx, "o3"); !errors.Is(err, bot.ErrRespecGoldNotWired) {
		t.Fatal(err)
	}
}

// paidMirror records what PayFake took so RespecGoldFake can see the order, as the fork's own ledger does.
type paidMirror struct {
	*d2dctl.PayFake
	paid map[string]bool
}

func (p *paidMirror) PayGold(ctx context.Context, amount int, order string) (d2dctl.PayResult, error) {
	r, err := p.PayFake.PayGold(ctx, amount, order)
	if err == nil {
		p.paid[order] = true
	}
	return r, err
}

// The app preset turns the plan switch on (free token only; the gold half is gated by goldRespecReady).
func TestDIdlePresetTurnsPlanSwitchOn(t *testing.T) {
	cfg := withPlayerTuning(bot.Config{}, ladderOptions{on: true, overlayDir: "x"})
	if cfg.Tuning["respec.planSwitch"] != 1 {
		t.Fatalf("preset: %v", cfg.Tuning["respec.planSwitch"])
	}
}
