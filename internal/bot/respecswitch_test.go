package bot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

// The player's plan switch through the chore (card planrespecgo): the desk writes the intent, the chore runs it.

var switchCases = []struct {
	name   string
	class  d2.Class
	src    string
	target string
}{
	{"sorceress", d2.Sorceress, sorcSrc, "sorceress_normal30_vit"},
	{"paladin", d2.Paladin, palSrc, "paladin-normal30-v2"},
}

func (g *respecRig) order(kind string, price int) {
	g.t.Helper()
	in := points.RespecIntent{Kind: kind, Order: "plan-switch-1", Price: price, Difficulty: "normal", AtClvl: 26, To: g.target, Table: g.src}
	if err := g.store.BeginRespec(in, g.clock.Now()); err != nil {
		g.t.Fatal(err)
	}
}

// wantName is the table name inside the file a build is loaded from (it may differ from the file stem).
func wantName(t *testing.T, build string) string {
	t.Helper()
	b, err := leveler.LoadBuild(build, "")
	if err != nil {
		t.Fatal(err)
	}
	return b.Name
}

type switchRig struct {
	*respecRig
	src, target string
	paid        []string
	resets      int
}

func newSwitchRig(t *testing.T, c struct {
	name   string
	class  d2.Class
	src    string
	target string
}) *switchRig {
	g := &switchRig{respecRig: newRespecRig(t, c.class, c.src, 26), src: c.src, target: c.target}
	g.respecRig.src, g.respecRig.target = c.src, c.target
	return g
}

func (g *switchRig) wireGold() {
	g.r.d.Respec.PayGold = func(_ context.Context, amount int, order string) error {
		g.paid = append(g.paid, order+":"+string(rune('0'+amount/1000)))
		return nil
	}
	g.r.d.Respec.GoldReset = func(context.Context, string) (RespecReadback, error) {
		g.resets++
		g.w.set(func(w *world) { w.skillPts, w.statPts = g.ak.skillPts, g.ak.statPts })
		return RespecReadback{SkillsZero: true, SkillPts: g.ak.skillPts, StatPts: g.ak.statPts, Token: g.ak.tok}, nil
	}
}

func TestSwitchFreeThroughAkara(t *testing.T) {
	for _, c := range switchCases {
		t.Run(c.name, func(t *testing.T) {
			g := newSwitchRig(t, c)
			g.r.d.Respec.NoPlanSteps = true // only the player's order may act
			if acted, _ := g.step(false); acted || len(g.ak.calls) != 0 {
				t.Fatalf("acted without an order: %v", g.ak.calls)
			}
			g.order(points.SpendFree, 0)
			if acted, hold := g.step(false); !acted || hold {
				t.Fatalf("acted %v hold %v calls %v", acted, hold, g.ak.calls)
			}
			st := g.store.Get()
			if st.Build != c.target || !st.Locked || st.FreeRespecs["normal"] != points.RespecDone || st.Respecs != 0 || st.RespecIntent != nil || st.ActiveTable != "" {
				t.Fatalf("hero file %+v", st)
			}
			if g.ak.spent == nil || g.ak.spent.Name != wantName(t, c.target) || g.ak.count("confirm") != 1 {
				t.Fatalf("spent %v calls %v", g.ak.spent, g.ak.calls)
			}
			if acted, _ := g.step(false); acted {
				t.Fatal("ran again")
			}
		})
	}
}

func TestSwitchGoldPaysOnceAndLeavesTheToken(t *testing.T) {
	for _, c := range switchCases {
		t.Run(c.name, func(t *testing.T) {
			g := newSwitchRig(t, c)
			g.r.d.Respec.NoPlanSteps = true
			g.wireGold()
			g.ak.tok = d2.TokenUsed // the free one is gone: that is why gold
			g.order(points.SpendGold, 3000)
			if acted, _ := g.step(false); !acted {
				t.Fatalf("calls %v", g.ak.calls)
			}
			st := g.store.Get()
			if st.Build != c.target || st.Respecs != 1 || st.FreeRespecs["normal"] != "" || st.RespecIntent != nil {
				t.Fatalf("hero file %+v", st)
			}
			if len(g.paid) != 1 || g.paid[0] != "plan-switch-1:3" || g.resets != 1 || g.ak.count("walk")+g.ak.count("confirm") != 0 {
				t.Fatalf("paid %v resets %d calls %v", g.paid, g.resets, g.ak.calls)
			}
			if g.ak.spent == nil || g.ak.spent.Name != wantName(t, c.target) {
				t.Fatalf("spent %v", g.ak.spent)
			}
		})
	}
}

func TestSwitchGoldNotWiredPaysNothing(t *testing.T) {
	g := newSwitchRig(t, switchCases[0])
	g.r.d.Respec.NoPlanSteps = true
	g.ak.tok = d2.TokenUsed
	g.order(points.SpendGold, 3000)
	g.step(false)
	st := g.store.Get()
	if st.Build != g.src || st.Respecs != 0 || st.RespecIntent != nil || len(g.ak.calls) != 0 {
		t.Fatalf("state moved: %+v calls %v", st, g.ak.calls)
	}
	if len(g.asks) != 1 || !strings.Contains(g.asks[0], "Plan switch did not start") || !strings.Contains(g.asks[0], "nothing was spent") {
		t.Fatalf("asks %v", g.asks)
	}
}

func TestSwitchFreeFailureNeverBurnsTheToken(t *testing.T) {
	g := newSwitchRig(t, switchCases[1])
	g.r.d.Respec.NoPlanSteps = true
	g.ak.failAt, g.ak.failMany = "walk", true
	g.order(points.SpendFree, 0)
	for i := 0; i < respecMaxBackoffs+1; i++ {
		g.step(false)
		g.clock.Sleep(respecBackoff)
	}
	st := g.store.Get()
	if st.RespecIntent != nil || st.FreeRespecs["normal"] != "" || st.Build != g.src || st.Respecs != 0 {
		t.Fatalf("hero file %+v", st)
	}
	if len(g.asks) != 1 || !strings.Contains(g.asks[0], "Plan switch did not work") {
		t.Fatalf("asks %v", g.asks)
	}
}

func TestSwitchGoldCrashBeforeResetRetriesWithTheSameOrder(t *testing.T) {
	g := newSwitchRig(t, switchCases[0])
	g.r.d.Respec.NoPlanSteps = true
	g.wireGold()
	fail := true
	reset := g.r.d.Respec.GoldReset
	g.r.d.Respec.GoldReset = func(ctx context.Context, order string) (RespecReadback, error) {
		if fail {
			fail = false
			return RespecReadback{}, errors.New("verb lost")
		}
		return reset(ctx, order)
	}
	g.ak.tok = d2.TokenUsed
	g.order(points.SpendGold, 3000)
	g.step(true)
	g.clock.Sleep(respecBackoff)
	g.step(true)
	if st := g.store.Get(); st.Respecs != 1 || st.Build != g.target || st.RespecIntent != nil {
		t.Fatalf("hero file %+v", st)
	}
	if len(g.paid) != 2 || g.paid[0] != g.paid[1] { // the fork answers a repeated id with paid 0
		t.Fatalf("paid %v", g.paid)
	}
}

// Without an order the plan's own step still runs when only the player's switch is on, but not when NoPlanSteps says so;
// the plan-driven tests in respec_test.go cover the default (NoPlanSteps false).
func TestSwitchOnlyModeKeepsPlanStepsClosed(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	g.r.d.Respec.NoPlanSteps = true
	if acted, _ := g.step(false); acted || len(g.ak.calls) != 0 {
		t.Fatalf("plan step ran: %v", g.ak.calls)
	}
}
