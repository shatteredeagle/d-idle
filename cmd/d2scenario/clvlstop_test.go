package main

import (
	"fmt"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
)

func feedAll(k *clvlStop, lines ...string) (fired bool) {
	for _, l := range lines {
		fired = k.Feed([]byte(l), time.Time{}) || fired
	}
	return fired
}

func pace(min int, ticks int) string {
	return fmt.Sprintf(`{"msg":"pace","virtual":%d,"ticks":%d}`, int64(min)*60_000_000_000, ticks)
}
func minute(clvl, deaths int) string {
	return fmt.Sprintf(`{"msg":"minute","clvl":%d,"deaths":%d}`, clvl, deaths)
}

func TestClvlStopFiresOnTarget(t *testing.T) {
	k := newClvlStop(3)
	if feedAll(k, pace(10, 100), minute(1, 0), pace(20, 200), minute(2, 0), minute(2, 0), `not json`, `{"msg":"other"}`) {
		t.Fatal("fired below the target")
	}
	if !feedAll(k, pace(31, 310), minute(3, 1)) || !k.didFire() {
		t.Fatal("did not fire at the target")
	}
	r := k.record()
	if !r.Reached || r.MinToTarget != 4 || r.PaceMin != 31 || r.TicksTo != 310 || r.Deaths != 1 || r.ClvlAtMin[2] != 2 || r.ClvlEnd != 3 {
		t.Fatalf("%+v", r)
	}
	if k.Feed([]byte(minute(4, 9)), time.Time{}) || k.record().ClvlEnd != 3 {
		t.Fatal("a fired stop must ignore later lines")
	}
}

func TestClvlStopCensored(t *testing.T) {
	k := newClvlStop(18)
	feedAll(k, pace(5, 50), minute(1, 0), pace(2400, 24000), minute(9, 2))
	r := k.record()
	if r.Reached || k.didFire() || r.ClvlEnd != 9 || r.Deaths != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestClassifyMeasuredLevel(t *testing.T) {
	s := scenario.Scenario{Budget: scenario.Budget{StopOn: scenario.StopOnLevel}}
	if r := scenario.ClassifyMeasured(scenario.Result{Status: scenario.Blocked, Reason: "x"}, s, nil); r.Status != scenario.Void {
		t.Fatalf("blocked must be VOID: %s", r.Status)
	}
	if r := scenario.ClassifyMeasured(scenario.Result{Status: scenario.Red}, s, nil); r.Status != scenario.Red {
		t.Fatalf("a censored run stays RED: %s", r.Status)
	}
	if r := scenario.ClassifyMeasured(scenario.Result{Status: scenario.Green}, s, nil); r.Status != scenario.Green {
		t.Fatalf("green stays: %s", r.Status)
	}
}
