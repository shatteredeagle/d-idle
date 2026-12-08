package main

import (
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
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
	}, func() bool { return true })
	var _ *points.SwitchHooks = h
	if h.Token(1) != d2.TokenUsed || h.Token(0) != d2.TokenUnknown || h.GoldReady || !h.Measured() {
		t.Fatalf("hooks %+v", h)
	}
}
