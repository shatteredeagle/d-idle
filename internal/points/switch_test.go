package points

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// switchRig is a locked hero of one class with a second plan to switch to and settable live conditions.
type switchRig struct {
	f      *allocFake
	d      *Desk
	tok    d2.RespecToken
	gold   bool
	stash  int
	meas   bool
	from   string
	target string
}

func newSwitchRig(t *testing.T, class d2.Class, from, target string) *switchRig {
	r := &switchRig{f: newAllocFake(class), tok: d2.TokenOpen, gold: true, stash: 100000, from: from, target: target}
	r.f.p.Level, r.f.p.Area, r.f.p.Act = 20, 1, 0 // Rogue Encampment
	r.d = r.f.desk(t, t.TempDir())
	old := r.d.c.Builds
	r.d.c.Builds = func() []BuildInfo {
		return append(old(), BuildInfo{Name: "sor_b", Class: "sorceress", Tier: BuildSupported, Label: "sor b"})
	}
	if r := r.d.SetBuild(from, false); !r.OK {
		t.Fatalf("lock: %+v", r)
	}
	r.d.SetSwitch(&SwitchHooks{Token: func(int) d2.RespecToken { return r.tok }, GoldReady: r.gold, Measured: func() bool { return r.meas }})
	r.d.sw.GoldReady = r.gold
	r.d.c.Player = func() *d2.Player { q := r.f.p; q.StashGold = r.stash; return &q }
	return r
}

var switchClasses = []struct {
	name         string
	class        d2.Class
	from, target string
}{
	{"paladin", d2.Paladin, "pal_a", "paladin-normal30-v2"},
	{"sorceress", d2.Sorceress, "sor_a", "sor_b"},
}

func TestSwitchFreeFirstTwoClasses(t *testing.T) {
	for _, c := range switchClasses {
		t.Run(c.name, func(t *testing.T) {
			r := newSwitchRig(t, c.class, c.from, c.target)
			v := r.d.BuildView().Respec
			if v.Switch == nil || !v.Switch.Legal || v.Switch.Spend != SpendFree || v.Switch.Sentence != "This spends your free respec at Akara." || !v.Available {
				t.Fatalf("view %+v %+v", v, v.Switch)
			}
			// without confirm nothing is written and the sentence is the one to show
			if rep := r.d.SwitchPlan(c.target, false, SpendFree); rep.OK || !rep.NeedsConfirm || rep.Code != "confirm" || !strings.Contains(rep.Reason, "free respec") || r.d.store.Get().RespecIntent != nil {
				t.Fatalf("no confirm: %+v", rep)
			}
			rep := r.d.SwitchPlan(c.target, true, SpendFree)
			in := r.d.store.Get().RespecIntent
			if !rep.OK || rep.Spend != SpendFree || in == nil || in.Kind != SpendFree || in.To != c.target || in.Table != c.from || in.Difficulty != "normal" || in.Price != 0 {
				t.Fatalf("order: %+v %+v", rep, in)
			}
			if v := r.d.BuildView().Respec; v.Available || !strings.Contains(v.Switch.Why, "already running") {
				t.Errorf("while running: %+v", v.Switch)
			}
			// the reset is read back: the lock moves, the FREE counter is booked, the paid one is not touched
			if ok, err := r.d.store.ResetDone(time.Unix(2000, 0)); !ok || err != nil {
				t.Fatal(ok, err)
			}
			s := r.d.store.Get()
			if s.Build != c.target || !s.Locked || s.ActiveTable != "" || s.FreeRespecs["normal"] != RespecDone || s.Respecs != 0 || s.LockedAtLevel != 20 {
				t.Errorf("after reset %+v", s)
			}
			if err := r.d.store.CompleteRespec("normal", c.target, time.Unix(2001, 0)); err != nil {
				t.Fatal(err)
			}
			if s := r.d.store.Get(); s.RespecIntent != nil || s.Build != c.target || s.ActiveTable != "" {
				t.Errorf("after complete %+v", s)
			}
		})
	}
}

func TestSwitchFreeSpentThenGold(t *testing.T) {
	for _, c := range switchClasses {
		t.Run(c.name, func(t *testing.T) {
			r := newSwitchRig(t, c.class, c.from, c.target)
			r.tok = d2.TokenUsed
			price := RespecPrice(RespecParams{BaseGold: 500, PerLevel: 100, MinGold: 1000}, 20, 0)
			v := r.d.BuildView().Respec.Switch
			if !v.Legal || v.Spend != SpendGold || v.Price != price || !strings.Contains(v.Sentence, "costs") {
				t.Fatalf("view %+v", v)
			}
			// a page that showed the free sentence must be told, not charged
			if rep := r.d.SwitchPlan(c.target, true, SpendFree); rep.OK || rep.Code != "changed" || rep.Spend != SpendGold || r.d.store.Get().RespecIntent != nil {
				t.Fatalf("changed: %+v", rep)
			}
			if rep := r.d.SwitchPlan(c.target, true, SpendGold); !rep.OK || rep.Price != price {
				t.Fatalf("order: %+v", rep)
			}
			in := r.d.store.Get().RespecIntent
			if in.Kind != SpendGold || in.Price != price || in.Order == "" {
				t.Errorf("intent %+v", in)
			}
			r.d.store.ResetDone(time.Unix(2000, 0))
			if s := r.d.store.Get(); s.Respecs != 1 || s.FreeRespecs["normal"] != "" || s.Build != c.target {
				t.Errorf("gold counters %+v", s)
			}
		})
	}
}

func TestSwitchRefusals(t *testing.T) {
	r := newSwitchRig(t, d2.Paladin, "pal_a", "paladin-normal30-v2")
	cases := []struct {
		name string
		set  func()
		want string
	}{
		{"fight", func() { r.f.busy = true }, "fight"},
		{"field", func() { r.f.p.Area = 3 }, "town"},
		{"act IV with the token open", func() { r.f.p.Act = 3 }, "Act I"},
		{"unknown token", func() { r.tok = d2.TokenUnknown }, "does not say"},
		{"measured", func() { r.meas = true }, "measured"},
		{"used and short", func() { r.tok, r.stash = d2.TokenUsed, 10 }, "short"},
		{"used and no gold verb", func() { r.tok, r.d.sw.GoldReady = d2.TokenUsed, false }, "not available yet"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r.f.busy, r.f.p.Area, r.f.p.Act, r.tok, r.stash, r.meas, r.d.sw.GoldReady = false, 1, 0, d2.TokenOpen, 100000, false, true
			c.set()
			rep := r.d.SwitchPlan("paladin-normal30-v2", true, "")
			if rep.OK || rep.Status != 409 || rep.Code != "not_now" || !strings.Contains(rep.Reason, c.want) {
				t.Fatalf("%+v", rep)
			}
			if v := r.d.BuildView().Respec; v.Available || v.Switch.Why == "" {
				t.Errorf("view %+v", v.Switch)
			}
			if r.d.store.Get().RespecIntent != nil || r.d.store.Get().Build != "pal_a" {
				t.Errorf("state moved: %+v", r.d.store.Get())
			}
		})
	}
	// auto-spend off, same plan, other class, unknown, and the knob off
	r.f.busy, r.f.p.Area, r.f.p.Act, r.tok = false, 1, 0, d2.TokenOpen
	if rep := r.d.SwitchPlan("pal_a", true, ""); !rep.OK || !rep.Already {
		t.Errorf("same plan: %+v", rep)
	}
	if rep := r.d.SwitchPlan("sor_a", true, ""); rep.Code != "other_class" {
		t.Errorf("class: %+v", rep)
	}
	if rep := r.d.SwitchPlan("nope", true, ""); rep.Code != "unknown_build" {
		t.Errorf("unknown: %+v", rep)
	}
	r.d.store.SetAutopilot(false, time.Unix(5, 0))
	if rep := r.d.SwitchPlan("paladin-normal30-v2", true, ""); rep.Code != "not_now" || !strings.Contains(rep.Reason, "Auto-spend") {
		t.Errorf("auto-spend off: %+v", rep)
	}
	r.d.SetSwitch(nil)
	if rep := r.d.SwitchPlan("paladin-normal30-v2", true, ""); rep.Code != "off" {
		t.Errorf("knob off: %+v", rep)
	}
	if v := r.d.BuildView().Respec; v.Switch != nil || v.Available {
		t.Errorf("knob off view: %+v", v)
	}
	if rep := r.d.SetBuild("paladin-normal30-v2", true); rep.Code != "locked" || !strings.Contains(rep.Reason, "not available yet") {
		t.Errorf("today's refusal changed: %+v", rep)
	}
}

// With no gold verb in the fork the page spends the free token when open, and once it is used shows a plain reason
// instead of a button: nothing is paid.
func TestSwitchNoGoldVerbTwoClasses(t *testing.T) {
	for _, c := range switchClasses {
		t.Run(c.name, func(t *testing.T) {
			r := newSwitchRig(t, c.class, c.from, c.target)
			r.d.sw.GoldReady = false
			if v := r.d.BuildView().Respec.Switch; !v.Legal || v.Spend != SpendFree {
				t.Fatalf("free token open: %+v", v)
			}
			r.tok = d2.TokenUsed
			v := r.d.BuildView().Respec.Switch
			if v.Legal || !strings.Contains(v.Why, "not available yet") || !strings.Contains(v.Why, "nothing was spent") {
				t.Fatalf("token used: %+v", v)
			}
			if rep := r.d.SwitchPlan(c.target, true, ""); rep.OK || rep.Code != "not_now" || r.d.store.Get().RespecIntent != nil {
				t.Fatalf("order: %+v", rep)
			}
		})
	}
}
