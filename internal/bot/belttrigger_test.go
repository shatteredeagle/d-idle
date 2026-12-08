package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Treatment town.beltTrigger: the kit trip asks for one healing potion and needs a purse above 500; the knob at 0 keeps
// the kit minimums of resource.kitMinHP / kitMinMP.
func TestBeltTriggerKit(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, on := range []int{0, 1} {
			g, _ := kitRig(t, 12, true, true, 1)
			g.w.set(func(w *world) { w.class = class })
			g.e.Tune.Town.BeltTrigger = on
			s, _ := g.w.snapshot()
			k, known := g.r.kitRead(s)
			if !known {
				t.Fatalf("class %v: kit unreadable", class)
			}
			if on == 0 && k.minHP != g.e.Tune.Resource.KitMinHP {
				t.Errorf("class %v off: minHP %d, want the knob %d", class, k.minHP, g.e.Tune.Resource.KitMinHP)
			}
			if on == 1 && (k.minHP > 1 || k.minMP > 1) {
				t.Errorf("class %v on: minHP %d minMP %d, want at most 1", class, k.minHP, k.minMP)
			}
		}
	}
}
