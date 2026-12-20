package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// Card tpbuyfirst (RK6186): clvl 20, no scroll, 106 gold, the route guard kit on. The old order put the gold into two potions
// (the scroll needs price + tpScrollPotions potions) and the road guard "no town portal" held the hero. With the kit plan the
// scroll comes first as soon as the gold covers its price. Both families: the rule reads no class.
func TestRoadKitBuysTheScrollBeforeThePotions(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		for _, c := range []struct {
			name string
			kit  int
			want int
		}{{"road kit", 4, 1}, {"no road kit: potions first as before", 0, 0}} {
			t.Run(cls.String()+"/"+c.name, func(t *testing.T) {
				r := newRig(t)
				r.W.Player.Class = cls
				r.W.Player.Gold = 106
				r.W.Player.Level = 20
				r.Env.Tune.Resource.KitTPGold = 100
				r.Env.Tune.Resource.KitPotionGold = 30
				plan := town.ChorePlan{Potions: true, KitHealing: c.kit}
				rep, err := r.T.Chores(context.Background(), plan)
				if err != nil {
					t.Fatal(err)
				}
				if got := rep.Bought["Scroll of Town Portal"]; got != c.want {
					t.Fatalf("scrolls bought %d, want %d: %+v", got, c.want, rep.Bought)
				}
			})
		}
	}
}
