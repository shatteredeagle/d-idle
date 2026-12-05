package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// The task World (fillRoute) is the one that decides the gate and writes the `route guard:` line; the knob must reach it
// (probe docs/probes/mana-kit-fit-2026-12-04.md: it only reached guardWorld, so the knob changed nothing in a run).
func fitKitWhy(t *testing.T, class d2.Class, maxMana, potions, knob int) string {
	t.Helper()
	g := newRig(t)
	g.r.e.Tune.Route.ManaKitFit = knob
	p := &d2.Player{Level: 20, Class: class, MaxMana: maxMana}
	w := task.World{Level: 20, Potions: 4, HasTP: true, HasMerc: true, ManaPotions: potions, Caster: class.Caster()}
	g.r.fillRoute(&w, class, p)
	return task.RouteKitWhy(w)
}

func TestFillRouteManaKitFit(t *testing.T) {
	const flat = "mana potions < "
	for _, mana := range []int{35, 65} {
		if got := fitKitWhy(t, d2.Sorceress, mana, 1, 1); got != "" {
			t.Errorf("sorceress %d mana, knob 1, 1 potion: %q, want open", mana, got)
		}
		if got := fitKitWhy(t, d2.Sorceress, mana, 1, 0); !strings.Contains(got, flat) {
			t.Errorf("sorceress %d mana, knob 0, 1 potion: %q, want the flat floor", mana, got)
		}
		if got := fitKitWhy(t, d2.Sorceress, mana, 0, 1); !strings.Contains(got, "0 mana potions") {
			t.Errorf("sorceress %d mana, knob 1, no potion: %q, want closed", mana, got)
		}
	}
	// A class without a percent (Necromancer: caster, Paladin: no mana floor) is unchanged by the knob.
	for _, c := range []d2.Class{d2.Necromancer, d2.Paladin} {
		on, off := fitKitWhy(t, c, 65, 1, 1), fitKitWhy(t, c, 65, 1, 0)
		if on != off {
			t.Errorf("%v: knob 1 %q, knob 0 %q, want the same", c, on, off)
		}
	}
	if got := fitKitWhy(t, d2.Necromancer, 65, 1, 1); !strings.Contains(got, flat) {
		t.Errorf("necromancer keeps the flat floor, got %q", got)
	}
}
