package task_test

import (
	"testing"

	"d2lod-bot/internal/task"
)

// Treatment town.beltTrigger: the road kit is "no healing potion" for a hero that could buy one, never a count.
func TestBeltTriggerRoadKit(t *testing.T) {
	for _, caster := range []bool{false, true} {
		thin := func(w *task.World) { // 1 potion, 1 portal charge, 1 mana potion: every count floor would refuse
			w.HasMerc, w.Caster, w.Potions, w.ManaPotions, w.TPKnown, w.TPCharges = true, caster, 1, 1, true, 1
		}
		if why := task.RouteKitWhy(routeWorld(12, thin)); why == "" {
			t.Fatalf("caster %v: the count gate must refuse without the treatment", caster)
		}
		cases := []struct {
			name string
			mut  func(*task.World)
			want string
		}{
			{"thin counts pass", thin, ""},
			{"no potion, can buy", func(w *task.World) { thin(w); w.Potions, w.Gold = 0, 600 }, "no healing potion"},
			{"no potion, gold 500", func(w *task.World) { thin(w); w.Potions, w.Gold = 0, 500 }, ""},
			{"no potion, clvl 2", func(w *task.World) { thin(w); w.Potions, w.Gold, w.Level = 0, 600, 2 }, ""},
			{"no portal still counts", func(w *task.World) { thin(w); w.HasTP = false }, "no town portal"},
		}
		for _, c := range cases {
			w := routeWorld(12, func(w *task.World) { c.mut(w); w.BeltTrigger = true })
			if got := task.RouteKitWhy(w); got != c.want {
				t.Errorf("caster %v %s: %q, want %q", caster, c.name, got, c.want)
			}
			if got := task.RouteLeaveWhy(w); got != c.want {
				t.Errorf("caster %v %s (leave): %q, want %q", caster, c.name, got, c.want)
			}
		}
	}
}
