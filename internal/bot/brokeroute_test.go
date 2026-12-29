package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// GA6188 (seed 6188): a hero with no scroll and no gold is refused the road kit's portal for as long as it stays broke. The
// broke waiver (route.brokeWaiveMin, retired 2026-12-28) is gone: no wait lifts the refusal. Two classes.
func TestBrokeHeroStaysRefusedForTheScroll(t *testing.T) {
	const farOasis, lair3 = 43, 64
	const refusal = "no town portal for the act2_maggot_lair road"
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
		g.w.set(func(w *world) {
			w.class, w.level, w.area, w.maxL, w.life = class, 30, farOasis, 1400, 1400
			w.gold0, w.stash0 = 10, 0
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
		for _, wait := range []time.Duration{0, 31 * time.Minute, 10 * time.Hour} {
			g.clock.Sleep(wait)
			g.r.poll()
			if got := g.r.earlyRouteWhy(g.r.latest(), lair3); !strings.Contains(got, refusal) {
				t.Errorf("%v after %v: early guard %q, want the refusal", class, wait, got)
			}
			if got := g.r.admitEnter(g.r.latest(), lair3); !strings.Contains(got, refusal) {
				t.Errorf("%v after %v: admit path %q, want the refusal", class, wait, got)
			}
		}
	}
}
