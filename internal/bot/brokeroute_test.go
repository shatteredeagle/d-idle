package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// GA6188 (seed 6188): clvl 20 for 30 virtual hours, gold 10, stash 0, no scroll. The road guard held the only leveling area for
// the missing portal scroll the hero could not buy. With route.brokeWaiveMin set, a hero that cannot pay a scroll is let through
// after that many virtual minutes at one clvl; with it 0 (the, the default) the refusal is today's. Two classes.
func TestBrokeRouteWaiver(t *testing.T) {
	const farOasis, lair3 = 43, 64
	const refusal = "no town portal for the act2_maggot_lair road"
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			name         string
			waiveMin     int
			gold, stash  int
			wait         time.Duration
			wantRefusal  bool
			levelUpAfter bool
		}{
			{"default off: today's refusal", 0, 10, 0, 10 * time.Hour, true, false},
			{"broke before the delay", 30, 10, 0, 29 * time.Minute, true, false},
			{"broke after the delay: waived", 30, 10, 0, 31 * time.Minute, false, false},
			{"can pay a scroll: sent to town", 30, 200, 0, 10 * time.Hour, true, false},
			{"stash pays the scroll", 30, 10, 500, 10 * time.Hour, true, false},
			{"a level up alone does not restart the clock", 30, 10, 0, 31 * time.Minute, false, true},
		} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {
				tu.Route.EarlyRoute = 1
				tu.Route.BrokeWaiveMin = tc.waiveMin
			})
			g.w.set(func(w *world) {
				w.class, w.level, w.area, w.maxL, w.life = class, 30, farOasis, 1400, 1400
				w.gold0, w.stash0 = tc.gold, tc.stash
				var keep []d2.Unit
				for _, u := range w.items {
					if u.Class != 1 && u.Class != 5 { // no portal scroll
						keep = append(keep, u)
					}
				}
				for i := 0; i < 4; i++ {
					keep = append(keep, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
				}
				w.items = keep
			})
			g.r.poll()
			if got := g.r.earlyRouteWhy(g.r.latest(), lair3); !strings.Contains(got, refusal) {
				// the first ask arms the clock, so it is refused in every case
				t.Errorf("%v %s: first ask %q, want the refusal", class, tc.name, got)
			}
			g.clock.Sleep(tc.wait)
			if tc.levelUpAfter {
				g.w.set(func(w *world) { w.level = 31 })
			}
			g.r.poll()
			got := g.r.earlyRouteWhy(g.r.latest(), lair3)
			if has := strings.Contains(got, refusal); has != tc.wantRefusal {
				t.Errorf("%v %s: early guard %q, want refusal=%v", class, tc.name, got, tc.wantRefusal)
			}
			if got := g.r.admitEnter(g.r.latest(), lair3); strings.Contains(got, refusal) != tc.wantRefusal {
				t.Errorf("%v %s: admit.MayEnter path %q, want refusal=%v", class, tc.name, got, tc.wantRefusal)
			}
		}
	}
	if env.DefaultRouteTuning().BrokeWaiveMin != 0 {
		t.Fatal("route.brokeWaiveMin must default to 0")
	}
}
