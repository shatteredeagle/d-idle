package bot

import (
	"strings"
	"testing"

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
