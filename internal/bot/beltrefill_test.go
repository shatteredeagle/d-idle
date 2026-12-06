package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
)

// beltRefillRig is a hero of the class at clvl 16 with the given potions in the belt and the pack (fakeCatalog: class 1
// healing, class 8 mana) and one hostile at the given distance (0 = none). The fake townsman says the belt can take them
// when the pack holds any potion.
func beltRefillRig(t *testing.T, class d2.Class, beltHP, beltMP, packHP, packMP, hostileAt int) (*rig, *beltFillFake, *d2.Snapshot) {
	t.Helper()
	g := newRig(t)
	bf := &beltFillFake{fakeTown: g.town, needs: packHP+packMP > 0}
	g.r.d.Town = bf
	var items []d2.Unit
	id := uint32(100)
	add := func(class int, where d2.Container, n int) {
		for ; n > 0; n-- {
			id++
			items = append(items, d2.Unit{ID: id, Type: d2.TypeItem, Class: class, Item: &d2.Item{Where: where}})
		}
	}
	add(1, d2.ContBelt, beltHP)
	add(8, d2.ContBelt, beltMP)
	add(1, d2.ContInventory, packHP)
	add(8, d2.ContInventory, packMP)
	g.w.set(func(w *world) { w.class, w.level, w.items, w.area = class, 16, items, 2 })
	g.r.poll()
	s := g.r.latest()
	if hostileAt > 0 {
		s.Monsters = append(s.Monsters, d2.Unit{ID: 9, Type: d2.TypeMonster, Class: 10, Mode: d2.MonModeStand, X: s.Player.X + hostileAt, Y: s.Player.Y})
	}
	return g, bf, s
}

// A belt gap, a matching pack potion and nothing near: refill. Monsters near: no refill. Empty pack: none. The mana
// column for the Sorceress and the healing column for the Paladin, one rule (counts only, no class named).
func TestBeltRefillGapAndQuiet(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		class                          d2.Class
		beltHP, beltMP, packHP, packMP int
		hostileAt                      int
		want                           bool
	}{
		{"sorc mana gap, quiet", d2.Sorceress, 4, 0, 0, 3, 0, true},
		{"sorc mana gap, hostile at 20 (outside the calm radius)", d2.Sorceress, 4, 0, 0, 3, 20, true},
		{"sorc mana gap, hostile at 8", d2.Sorceress, 4, 0, 0, 3, 8, false},
		{"sorc empty pack", d2.Sorceress, 4, 0, 0, 0, 0, false},
		{"pal healing gap, quiet", d2.Paladin, 0, 0, 4, 0, 0, true},
		{"pal healing gap, hostile at 20", d2.Paladin, 0, 0, 4, 0, 20, true},
		{"pal healing gap, hostile at 8", d2.Paladin, 0, 0, 4, 0, 8, false},
		{"pal empty pack", d2.Paladin, 0, 0, 0, 0, 0, false},
	} {
		g, bf, s := beltRefillRig(t, tc.class, tc.beltHP, tc.beltMP, tc.packHP, tc.packMP, tc.hostileAt)
		if got := g.r.beltFillStep(context.Background(), s); got != tc.want || (bf.calls == 1) != tc.want {
			t.Errorf("%s: refilled %v (calls %d), want %v", tc.name, got, bf.calls, tc.want)
		}
	}
}

// The refill is rate bounded by resource.beltRefillSec and off at 0.
func TestBeltRefillRate(t *testing.T) {
	g, bf, s := beltRefillRig(t, d2.Sorceress, 4, 0, 0, 3, 0)
	g.r.e.Tune.Resource.BeltRefillSec = 0
	if g.r.beltFillStep(context.Background(), s) || bf.calls != 0 {
		t.Fatal("refilled with the knob at 0")
	}
}

// The road guard counts belt potions as the combat stock; pack potions the belt could take count only once the refill has
// run or failed to move anything. Both classes; a pack with no belt room (needs false) counts as before.
func TestGuardCountsBeltOnly(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, bf, s := beltRefillRig(t, class, 1, 1, 3, 2, 0)
		if w := g.r.guardWorld(s); w.Potions != 1 || w.ManaPotions != 1 {
			t.Errorf("%v belt gap: guard sees %d healing, %d mana, want belt only 1 and 1", class, w.Potions, w.ManaPotions)
		}
		if k, _ := g.r.kitRead(s); k.HP != 1 {
			t.Errorf("%v belt gap: kit healing %d, want 1", class, k.HP)
		}
		bf.needs = false // the belt is full: the pack is spare stock
		if w := g.r.guardWorld(s); w.Potions != 4 || w.ManaPotions != 3 {
			t.Errorf("%v full belt: guard sees %d healing, %d mana, want 4 and 3", class, w.Potions, w.ManaPotions)
		}
		bf.needs = true
		g.r.loop.beltFillStuck.Store(true) // a fill that moved nothing must not hold the road shut
		if w := g.r.guardWorld(s); w.Potions != 4 {
			t.Errorf("%v stuck fill: guard sees %d healing, want 4", class, w.Potions)
		}
	}
}
