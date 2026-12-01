package task_test

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// manaFitWorld is a caster with the kit minus mana potions, the way the bot fills it with route.manaKitFit on: the
// percent comes from the class traits row, never from a literal here.
func manaFitWorld(t *testing.T, class d2.Class, maxMana, potions int) task.World {
	t.Helper()
	tr, err := d2.TraitsOf(class)
	if err != nil {
		t.Fatal(err)
	}
	return routeWorld(20, func(w *task.World) {
		w.Caster, w.HasMerc = tr.Caster, true
		w.ManaPotions = potions
		w.MaxMana, w.ManaKitBarPct, w.ManaPotRestore = maxMana, tr.ManaKitBarPct, 30
	})
}

func TestManaKitFitsThePool(t *testing.T) {
	const flat = "1 mana potions < 2 (caster)"
	cases := []struct {
		name    string
		class   d2.Class
		maxMana int
		have    int
		want    string
	}{
		{"sorceress 65 mana, 1 potion opens the road", d2.Sorceress, 65, 1, ""},
		{"sorceress 65 mana, none stays closed", d2.Sorceress, 65, 0, "0 mana potions < 1 (caster)"},
		{"sorceress 100 mana is asked the flat 2", d2.Sorceress, 100, 1, flat},
		{"necromancer has no percent: flat count unchanged", d2.Necromancer, 65, 1, flat},
		{"druid has no percent: flat count unchanged", d2.Druid, 65, 1, flat},
	}
	for _, c := range cases {
		w := manaFitWorld(t, c.class, c.maxMana, c.have)
		got := task.RouteKitWhy(w)
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: RouteKitWhy %q, want %q", c.name, got, c.want)
		}
	}
}

func TestManaKitOffKeepsTheFlatCount(t *testing.T) {
	w := manaFitWorld(t, d2.Sorceress, 65, 1)
	w.ManaKitBarPct = 0 // knob route.manaKitFit off
	if got := task.RouteKitWhy(w); !strings.Contains(got, "1 mana potions < 2 (caster)") {
		t.Errorf("knob off: %q", got)
	}
	w = manaFitWorld(t, d2.Sorceress, 0, 1) // max mana unreadable: flat count
	if got := task.RouteKitWhy(w); !strings.Contains(got, "< 2 (caster)") {
		t.Errorf("max mana unknown: %q", got)
	}
}
