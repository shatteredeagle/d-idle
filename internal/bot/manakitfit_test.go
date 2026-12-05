package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// The task World (fillRoute) is the one that decides the gate and writes the `route guard:` line; the mana fit must reach
// it (probe docs/probes/mana-kit-fit-2026-12-04.md; graduated 2026-12-04, no knob any more).
func fitKitWhy(t *testing.T, class d2.Class, maxMana, potions int) string {
	t.Helper()
	g := newRig(t)
	p := &d2.Player{Level: 20, Class: class, MaxMana: maxMana}
	w := task.World{Level: 20, Potions: 4, HasTP: true, HasMerc: true, ManaPotions: potions, Caster: class.Caster()}
	g.r.fillRoute(&w, class, p)
	return task.RouteKitWhy(w)
}

func TestFillRouteManaKitFit(t *testing.T) {
	for _, mana := range []int{35, 65} {
		if got := fitKitWhy(t, d2.Sorceress, mana, 1); got != "" {
			t.Errorf("sorceress %d mana, 1 potion: %q, want open (the flat floor was 2)", mana, got)
		}
		if got := fitKitWhy(t, d2.Sorceress, mana, 0); !strings.Contains(got, "0 mana potions < 1") {
			t.Errorf("sorceress %d mana, no potion: %q, want closed at 1", mana, got)
		}
	}
	if got := fitKitWhy(t, d2.Sorceress, 100, 1); !strings.Contains(got, "1 mana potions < 2") {
		t.Errorf("sorceress 100 mana keeps the flat 2: %q", got)
	}
	// A class without a percent: Necromancer (caster) keeps the flat floor, Paladin has no mana floor at all.
	if got := fitKitWhy(t, d2.Necromancer, 65, 1); !strings.Contains(got, "mana potions < 2") {
		t.Errorf("necromancer keeps the flat floor, got %q", got)
	}
	if got := fitKitWhy(t, d2.Paladin, 65, 0); strings.Contains(got, "mana potions") {
		t.Errorf("paladin has no mana floor, got %q", got)
	}
}
