package bot

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/task"
)

// Lab night 2026-11-28, drill.act2.shaft.stepexec: the hero spent its only portal scroll to leave a stall in Maggot Lair Level 1,
// came back by waypoint and walked in again. Inside the lair the early road guard refused the next step for the missing portal,
// the chores trip it inserted could not reach town without one, and the chunk was parked: the hero idled in the lair. The kit is
// an entry rule: from Far Oasis the road stays closed, from inside the road (level 1 asking for level 3) it is open. A level or
// life floor still closes it. Two classes.
func TestEarlyRoadKitIsAnEntryRule(t *testing.T) {
	const farOasis, lair1, lair3 = 43, 62, 64
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			area, level int
			want        string
		}{
			{farOasis, 30, "no town portal for the act2_maggot_lair road"},
			{lair1, 30, ""},
			{lair1, 12, "needed for the act2_maggot_lair road"},
		} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1; tu.Route.RoadFloorsOff = 0 })
			g.w.set(func(w *world) {
				w.class, w.level, w.area, w.maxL, w.life = class, tc.level, tc.area, 1400, 1400
				var keep []d2.Unit
				for _, u := range w.items {
					if u.Class != 1 && u.Class != 5 { // no portal scroll; the potions are set below
						keep = append(keep, u)
					}
				}
				for i := 0; i < 4; i++ {
					keep = append(keep, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
				}
				w.items = keep
			})
			g.r.poll()
			got := g.r.earlyRouteWhy(g.r.latest(), lair3)
			if tc.want == "" && got != "" || tc.want != "" && !strings.Contains(got, tc.want) {
				t.Errorf("%v clvl %d in area %d: %q, want %q", class, tc.level, tc.area, got, tc.want)
			}
			var w task.World
			g.r.fillEarly(&w)
			if _, blocked := w.EarlyBlocked[lair3]; blocked != (tc.want != "") {
				t.Errorf("%v clvl %d in area %d: task layer blocked=%v, want %v", class, tc.level, tc.area, blocked, tc.want != "")
			}
		}
	}
}

// Review 15 H3: on the road, no portal, potions under the road's kit, the next level is the objective. The refusal is a
// hold (not kit-only), and nothing ended it: the hero stood in the approach level. It now makes a town trip due, whose
// reason is the log evidence ("town trip reason=..."). With a portal or with the kit in hand this rule stays silent.
func TestObjectiveKitRefusalWithoutPortalWalksHome(t *testing.T) {
	const lair1, lair3 = 62, 64
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			name    string
			potions int
			portal  bool
			want    bool
		}{{"no portal, no potions", 0, false, true}, {"portal, no potions", 0, true, false}, {"no portal, kit in hand", 4, false, false}} {
			t.Run(class.String()+"/"+tc.name, func(t *testing.T) {
				g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
				g.w.set(func(w *world) {
					w.class, w.level, w.area, w.maxL, w.life = class, 30, lair1, 1400, 1400
					var keep []d2.Unit
					for _, u := range w.items {
						if u.Class != 1 && u.Class != 5 {
							keep = append(keep, u)
						}
					}
					for i := 0; i < tc.potions; i++ {
						keep = append(keep, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
					}
					if tc.portal {
						keep = append(keep, d2.Unit{ID: 790, Type: d2.TypeItem, Class: 5, Item: &d2.Item{Where: d2.ContInventory}})
					}
					w.items = keep
				})
				g.r.poll()
				s := g.r.latest()
				if got := g.r.resInput(s).HasTP; got != tc.portal {
					t.Fatalf("rig: portal %v, want %v", got, tc.portal)
				}
				why, kit := g.r.earlyRouteCheck(s, lair3)
				if tc.potions == 0 && (why == "" || kit != tc.portal) {
					t.Fatalf("objective level: why %q kitOnly %v", why, kit)
				}
				trip, ok := g.r.objectiveKitTrip(s)
				if ok != tc.want {
					t.Fatalf("objectiveKitTrip = %q %v, want %v", trip, ok, tc.want)
				}
				plan, _, due := g.r.choresDue(s)
				if tc.want && (!due || !plan.Potions || !strings.Contains(plan.Reason, "objective level refused with no portal")) {
					t.Fatalf("no trip home for the hold: due %v plan %+v", due, plan)
				}
				if !tc.want && strings.Contains(plan.Reason, "objective level refused") {
					t.Fatalf("trip rule fired: %q", plan.Reason)
				}
			})
		}
	}
}

// route.roadFloorsOff 1 lifts the level and life floors of the roads and keeps the kit; the default is 1 since card slroadfloors (owner 2026-12-23); 0 keeps the old refusal.
func TestRoadFloorsOffKnob(t *testing.T) {
	const lair3 = 64
	if env.DefaultRouteTuning().RoadFloorsOff != 1 {
		t.Fatal("route.roadFloorsOff must default to 1")
	}
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
		g.w.set(func(w *world) { w.class, w.level, w.area, w.maxL, w.life = class, 3, 62, 60, 60 })
		g.r.poll()
		if got := g.r.earlyRouteWhy(g.r.latest(), lair3); strings.Contains(got, "needed for the act2_maggot_lair road") {
			t.Errorf("%v shipped default: %q, floors must be off", class, got)
		}
		for _, off := range []int{0, 1} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1; tu.Route.RoadFloorsOff = off })
			g.w.set(func(w *world) { w.class, w.level, w.area, w.maxL, w.life = class, 3, 62, 60, 60 })
			g.r.poll()
			got := g.r.earlyRouteWhy(g.r.latest(), lair3)
			if off == 0 && !strings.Contains(got, "needed for the act2_maggot_lair road") {
				t.Errorf("%v default: %q, want the level refusal", class, got)
			}
			if off == 1 && strings.Contains(got, "needed for the act2_maggot_lair road") {
				t.Errorf("%v treatment: %q, floors must be off", class, got)
			}
		}
	}
}

// brokeRig is a hero at clvl 30 in Far Oasis with no scroll, four potions and max life 300 (above every life floor), holding the given gold. waiveMin is route.brokeWaiveMin.
func brokeRig(t *testing.T, class d2.Class, waiveMin, gold int, logs *strings.Builder) *rig {
	g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {
		tu.Route.EarlyRoute = 1
		tu.Route.RoadFloorsOff = 0
		tu.Route.BrokeWaiveMin = waiveMin
	})
	if logs != nil {
		g.r.e.Log = slog.New(slog.NewTextHandler(logs, nil))
	}
	g.w.set(func(w *world) {
		w.class, w.level, w.area, w.maxL, w.life = class, 30, 43, 300, 300
		w.gold0, w.stash0 = gold, 0
		var keep []d2.Unit
		for _, u := range w.items {
			if u.Class != 1 && u.Class != 5 {
				keep = append(keep, u)
			}
		}
		for i := 0; i < 4; i++ {
			keep = append(keep, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
		}
		w.items = keep
	})
	g.r.poll()
	return g
}

// Lane-lab RB6186 and card brokefarm: the waiver covers the portal of the kit only. A broke hero with enough life is held for the
// scroll until the delay, then let through; one with too little life is refused for life before and after it. The clock ignores a
// clvl move and the waiver logs its verdicts. Two families (the lair floor is melee 160, caster 90).
func TestBrokeWaiveCoversThePortalOnlyAndLogs(t *testing.T) {
	const lair3 = 64
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		var logs strings.Builder
		g := brokeRig(t, class, 30, 10, &logs)
		if got := g.r.earlyRouteWhy(g.r.latest(), lair3); !strings.Contains(got, "no town portal") {
			t.Fatalf("%v first ask %q, want the portal refusal", class, got)
		}
		g.clock.Sleep(29 * time.Minute)
		g.r.poll()
		if got := g.r.earlyRouteWhy(g.r.latest(), lair3); !strings.Contains(got, "no town portal") {
			t.Errorf("%v before the delay: %q, want the portal refusal", class, got)
		}
		g.clock.Sleep(2 * time.Minute)
		g.w.set(func(w *world) { w.level = 31 }) // a level move alone keeps the clock
		g.r.poll()
		if got := g.r.earlyRouteWhy(g.r.latest(), lair3); got != "" {
			t.Errorf("%v after the delay: %q, want the road open", class, got)
		}
		g.r.earlyRouteWhy(g.r.latest(), lair3)
		for _, want := range []string{"route waive refuse", "reason=clock", "route waive fire", "reason=\"broke and held\""} {
			if !strings.Contains(logs.String(), want) {
				t.Errorf("%v log lacks %q:\n%s", class, want, logs.String())
			}
		}
		if n := strings.Count(logs.String(), "route waive fire"); n != 1 {
			t.Errorf("%v: %d fire lines for one decision, want 1 (rate limit)", class, n)
		}
		g.w.set(func(w *world) { w.maxL, w.life = 80, 80 })
		g.r.poll()
		if got := g.r.earlyRouteWhy(g.r.latest(), lair3); !strings.Contains(got, "life ") {
			t.Errorf("%v waived with max life 80: %q, want the life refusal (the waiver never lifts it)", class, got)
		}
	}
}

func TestBrokeWaiveClockFlickerAndPayer(t *testing.T) {
	const lair3 = 64
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		ask := func(g *rig) string { g.r.poll(); return g.r.earlyRouteWhy(g.r.latest(), lair3) }
		// default 0: never waived
		g := brokeRig(t, class, 0, 10, nil)
		ask(g)
		g.clock.Sleep(10 * time.Hour)
		if got := ask(g); !strings.Contains(got, "no town portal") {
			t.Errorf("%v knob 0: %q, want the refusal", class, got)
		}
		price := g.r.e.Tune.Resource.KitTPGold
		// a hero that can pay for good is not waived
		g = brokeRig(t, class, 30, price+100, nil)
		ask(g)
		g.clock.Sleep(10 * time.Hour)
		if got := ask(g); !strings.Contains(got, "no town portal") {
			t.Errorf("%v can pay: %q, want the refusal", class, got)
		}
		// a flicker above the price shorter than the grace keeps the clock
		g = brokeRig(t, class, 30, 10, nil)
		ask(g)
		g.clock.Sleep(29 * time.Minute)
		g.w.set(func(w *world) { w.gold0 = price + 100 })
		ask(g)
		g.clock.Sleep(time.Minute)
		g.w.set(func(w *world) { w.gold0 = 10 })
		if got := ask(g); got != "" {
			t.Errorf("%v flicker: %q, want the waiver to hold", class, got)
		}
		// a stay above the price longer than the grace restarts the clock
		g = brokeRig(t, class, 30, 10, nil)
		ask(g)
		g.clock.Sleep(29 * time.Minute)
		g.w.set(func(w *world) { w.gold0 = price + 100 })
		ask(g)
		g.clock.Sleep(brokePayGrace + time.Minute)
		ask(g)
		g.w.set(func(w *world) { w.gold0 = 10 })
		g.clock.Sleep(2 * time.Minute)
		if got := ask(g); !strings.Contains(got, "no town portal") {
			t.Errorf("%v could pay for long: %q, want the clock restarted", class, got)
		}
	}
}

// TASK-75148 (RG6186): a clvl 20 hero in town, no scroll, 20 gold, held for the whole clock. The early-road waiver and the
// admission rows opened, but the needs_gold_farm step stayed refused by areaGuardWhy for Tamoe Highland (7): that area is
// RouteGuarded, so task.RouteWhy asks the kit and says "no town portal" without asking the waiver. The portal part of the
// kit must follow the waiver there too. Two families.
func TestBrokeWaiveOpensRouteGuardedGoldFarm(t *testing.T) {
	const tamoe = 7
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := brokeRig(t, class, 30, 20, nil)
		g.w.set(func(w *world) {
			w.level, w.area, w.maxL, w.life = 20, 1, 1400, 1400
			for i := 0; i < 2; i++ { // the RG6186 hero held two mana potions: only the portal is waived
				w.items = append(w.items, d2.Unit{ID: uint32(800 + i), Type: d2.TypeItem, Class: 8, Item: &d2.Item{Where: d2.ContBelt}})
			}
		})
		ask := func() string { g.r.poll(); return g.r.areaGuardWhy(g.r.latest(), tamoe) }
		if got := ask(); !strings.Contains(got, "no town portal") {
			t.Fatalf("%v before the delay: %q, want the portal refusal", class, got)
		}
		g.clock.Sleep(31 * time.Minute)
		if got := ask(); got != "" {
			t.Errorf("%v after the delay: %q, want the guarded area open", class, got)
		}
		// a hero that can pay is still sent for the scroll
		g = brokeRig(t, class, 30, 500, nil)
		g.w.set(func(w *world) {
			w.level, w.area, w.maxL, w.life = 20, 1, 1400, 1400
			for i := 0; i < 2; i++ { // the RG6186 hero held two mana potions: only the portal is waived
				w.items = append(w.items, d2.Unit{ID: uint32(800 + i), Type: d2.TypeItem, Class: 8, Item: &d2.Item{Where: d2.ContBelt}})
			}
		})
		ask = func() string { g.r.poll(); return g.r.areaGuardWhy(g.r.latest(), tamoe) }
		ask()
		g.clock.Sleep(10 * time.Hour)
		if got := ask(); !strings.Contains(got, "no town portal") {
			t.Errorf("%v can pay: %q, want the portal refusal", class, got)
		}
	}
}

// Card tpbuyfirst: the admit guard and the early route give the same verdict (the same words) for the same state under the
// waiver: refused before the delay and when the hero could pay, open after it. Both families.
func TestAdmitGuardAndEarlyRouteAgreeUnderTheWaiver(t *testing.T) {
	const lair3 = 64
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := brokeRig(t, class, 30, 10, nil)
		same := func(when string) string {
			t.Helper()
			s := g.r.latest()
			early, adm := g.r.earlyRouteWhy(s, lair3), g.r.admitEnter(s, lair3)
			if early != adm {
				t.Errorf("%v %s: early route %q, admit %q", class, when, early, adm)
			}
			return early
		}
		if got := same("first ask"); !strings.Contains(got, "no town portal") {
			t.Errorf("%v first ask %q, want the portal refusal", class, got)
		}
		g.clock.Sleep(31 * time.Minute)
		g.r.poll()
		if got := same("after the delay"); got != "" {
			t.Errorf("%v after the delay %q, want the road open", class, got)
		}
		g.w.set(func(w *world) { w.gold0 = 150 }) // can pay: the waiver gives way, both refuse again
		g.r.poll()
		if got := same("can pay"); !strings.Contains(got, "no town portal") {
			t.Errorf("%v can pay %q, want the portal refusal", class, got)
		}
	}
}
