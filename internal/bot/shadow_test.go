package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/env"
)

// The knob bot.arbiterShadow is gone (always on): a tuning.json that still names it loads and changes nothing.
func TestRetiredArbiterShadowKeyLoads(t *testing.T) {
	nt := env.DefaultTuning()
	want := nt.Bot
	if err := ApplyOverrides(&nt, map[string]float64{"bot.arbiterShadow": 0}); err != nil || nt.Bot != want {
		t.Fatalf("retired key: %v", err)
	}
	for _, k := range env.Knobs() {
		if k.Key == "bot.arbiterShadow" {
			t.Fatal("bot.arbiterShadow is still a knob")
		}
	}
}

func TestShadowOnLogsAndKeepsTheChain(t *testing.T) {
	g := newRig(t)
	g.r.arb.on = true
	g.w.set(func(w *world) { w.area = 5 })
	g.r.poll()
	for i := 0; i < 5; i++ {
		g.clock.Sleep(time.Second)
		g.r.runGoalShadowed(context.Background(), g.r.latest(), levelGoalControl())
	}
	if _, ok := g.r.Arbiter(); !ok {
		t.Fatal("no shadow decision")
	}
	if kv := g.r.arb.minuteKV(); len(kv) != 2 || !strings.Contains(kv[1].(string), "panics=0") {
		t.Fatalf("minute kv %v", kv)
	}
}

// Card shadowout: with bot.arbiterControl 0 the tick does not evaluate the shadow (no decision, no tick line source,
// no refusal bookkeeping) and the chain runs as before.
func TestShadowNotOnTheTickByDefault(t *testing.T) {
	g := newRig(t)
	g.w.set(func(w *world) { w.area = 5 })
	g.r.poll()
	for i := 0; i < 3; i++ {
		g.clock.Sleep(time.Second)
		g.r.runGoalShadowed(context.Background(), g.r.latest(), levelGoalControl())
	}
	g.r.arbRefused("needs_potions", "w")
	if _, ok := g.r.Arbiter(); ok || g.r.arb.sh != nil {
		t.Fatal("the shadow was evaluated on the tick")
	}
}

func TestChainFamily(t *testing.T) {
	for code, want := range map[string]string{WhyQuestStep: "quest", WhyTownTrip: "chores", WhyClaimTrip: "claim", "": "", "bogus": ""} {
		if got := chainFamily(code); got != want {
			t.Errorf("%q: %q want %q", code, got, want)
		}
	}
}

func TestRefusalBecomesArbiterTempIntent(t *testing.T) {
	for _, tc := range []struct{ need, want string }{{"needs_potions", "resupply/refill"}, {"too_weak", "level/level_up"}} {
		g := newRig(t)
		g.r.arb.on = true
		g.w.set(func(w *world) { w.area = 5 })
		g.r.poll()
		g.r.e.Tune.Bot.ResupplyPotions = 100
		g.r.arbRefused(tc.need, "w")
		g.clock.Sleep(time.Second)
		g.r.runGoalShadowed(context.Background(), g.r.latest(), levelGoalControl())
		d, ok := g.r.Arbiter()
		if !ok || d.Chosen == nil && len(d.Rejected) == 0 {
			t.Fatalf("%s: no decision", tc.need)
		}
		found := d.Chosen != nil && d.Chosen.Key() == tc.want
		for _, r := range d.Rejected {
			found = found || r.Intent.Key() == tc.want
		}
		if !found {
			t.Fatalf("%s: temporary intent %s not proposed: %s", tc.need, tc.want, d)
		}
	}
}
