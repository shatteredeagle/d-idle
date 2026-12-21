package town_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// carried counts the potions of one family (code prefix hp or mp) in belt and pack.
func carried(r *rig, prefix string) int {
	n := 0
	for _, u := range r.W.Items {
		if w := u.Item.Where; (w == d2.ContBelt || w == d2.ContInventory) && strings.HasPrefix(r.Env.Data.Items[u.Class].Code, prefix) {
			n++
		}
	}
	return n
}

// bufferRun runs one potion visit of class c with the given plan and gold; it returns the potions of prefix carried after.
func bufferRun(t *testing.T, c d2.Class, gold int, plan town.ChorePlan, prefix string, mutate func(*rig)) int {
	t.Helper()
	r := newRig(t)
	r.W.Player.Class, r.W.Player.Level, r.W.Player.Gold = c, 16, gold
	r.Env.Tune.Town.TPTomeMinGold = 1 << 30 // no tome is bought first (keeps the potions-first order): this test is about the buffer cells (a tome would take pack cells), the tome order is sleconportal_test.go
	r.W.Add("tsc", d2.ContInventory, 9, 3)
	if mutate != nil {
		mutate(r)
	}
	plan.Potions = true
	if _, err := r.T.Chores(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	return carried(r, prefix)
}

// PACKBUFFER: after the kit and a full belt the visit buys the class's spare potions: mana for the Sorceress, healing for
// the Paladin, both as plan data (no class in the shop), only with gold above the floor.
func TestPackBufferBoughtAfterTheKit(t *testing.T) {
	geartest.Need(t)
	for _, tc := range []struct {
		name   string
		class  d2.Class
		prefix string
		plan   func(buf int) town.ChorePlan
	}{
		{"sorceress mana", d2.Sorceress, "mp", func(b int) town.ChorePlan { return town.ChorePlan{KitMana: 2, BufMana: b} }},
		{"paladin healing", d2.Paladin, "hp", func(b int) town.ChorePlan { return town.ChorePlan{KitHealing: 4, BufHealing: b} }},
	} {
		base := bufferRun(t, tc.class, 3000, tc.plan(0), tc.prefix, nil)
		got := bufferRun(t, tc.class, 3000, tc.plan(3), tc.prefix, nil)
		if got-base != 3 {
			t.Errorf("%s: carried %d with a buffer of 3, %d without; want 3 more", tc.name, got, base)
		}
	}
}

// The buffer never takes the kit money: with the gold floor above the purse nothing extra is bought.
func TestPackBufferStopsAtTheGoldFloor(t *testing.T) {
	geartest.Need(t)
	for _, c := range []d2.Class{d2.Sorceress, d2.Paladin} {
		plan := town.ChorePlan{KitMana: 2, KitHealing: 4, BufMana: 3, BufHealing: 3}
		base := bufferRun(t, c, 3000, town.ChorePlan{KitMana: 2, KitHealing: 4}, "mp", nil)
		got := bufferRun(t, c, 3000, plan, "mp", func(r *rig) { r.Env.Tune.Resource.PackBufferGold = 100000 })
		if got != base {
			t.Errorf("%s: floor above the purse, carried %d mana, want the unbuffered %d", c, got, base)
		}
	}
}

// Potions take one cell each: a nearly full pack gets at most the cells it can spare.
func TestPackBufferCappedByFreeCells(t *testing.T) {
	geartest.Need(t)
	fill := func(r *rig) {
		r.Env.Tune.Resource.PackBufferKeepCells = 2
		// leave 4 cells free (the scroll at 9,3 is already there): 10 x 4 cells minus one scroll
		n := 0
		for x := 0; x < 10 && n < 35; x++ {
			for y := 0; y < 4 && n < 35; y++ {
				if x == 9 && y == 3 {
					continue
				}
				r.W.Add("vps", d2.ContInventory, x, y)
				n++
			}
		}
	}
	base := bufferRun(t, d2.Sorceress, 3000, town.ChorePlan{KitMana: 2}, "mp", fill)
	got := bufferRun(t, d2.Sorceress, 3000, town.ChorePlan{KitMana: 2, BufMana: 8}, "mp", fill)
	if d := got - base; d < 1 || d > 3 {
		t.Errorf("a pack with 4 free cells and 2 kept free: %d spare mana potions bought, want 1 to 3 (never 8)", d)
	}
}

// A recovering hero (PotionFloor) keeps its last gold for the kit: no buffer.
func TestPackBufferNotBoughtWhileRecovering(t *testing.T) {
	geartest.Need(t)
	base := bufferRun(t, d2.Sorceress, 3000, town.ChorePlan{PotionFloor: 2, KitMana: 2}, "mp", nil)
	got := bufferRun(t, d2.Sorceress, 3000, town.ChorePlan{PotionFloor: 2, KitMana: 2, BufMana: 5}, "mp", nil)
	if got != base {
		t.Errorf("recovery bought %d mana with a buffer, %d without", got, base)
	}
}
