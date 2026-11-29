package vaultkeep

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// tabsOn reopens the rig's store with loot.vaultTabs on and two 2 by 2 grid tabs, and gives the Keeper the placer and a
// fake footprint table (2 by 2 for every code: test data, not the game's).
func (d *drig) tabsOn(t *testing.T) {
	t.Helper()
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	size := func(string) (int, int, bool) { return 2, 2, true }
	_ = d.st.Close()
	st, err := vault.OpenHero(d.dir, d.hero, vault.Options{Capacity: func() int { return d.cap }, NoSync: true, Now: func() time.Time { return t0 },
		Tabs: func() bool { return true }, Footprint: size,
		StarterTabs: []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 2, Rows: 2}, {ID: "t1", Kind: vault.KindPlain, Cols: 2, Rows: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	d.st = st
	d.k.Placer, d.k.Footprint = vaultplace.New(cfg), size
}

// The piece that comes off on a direct Equip enters by the player chain: the main tab, then the plain tab, then (every
// tab full) the shelf; it is never refused for want of room and never left on the hero.
func TestDirectEquipDisplacedTakesThePlayerChain(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			d := directRig(t, class)
			d.tabsOn(t)
			want := []string{vault.MainTab, "t1", ""}
			for i, w := range want {
				d.wearOld("head", "cap", "Old Cap")
				id := d.add(10+i, "cap", "new"+string(rune('a'+i)))
				res := d.k.EquipEnqueue(context.Background(), id, "", false)
				if !res.OK || res.Where != "vault" {
					t.Fatalf("equip %d: %+v", i, res)
				}
				var got *vault.At
				found := false
				for _, r := range d.st.Dump() {
					if r.State == vault.Recorded && r.Found.Zone == "previously worn" && (r.At == nil) == (w == "") && (r.At == nil || r.At.Tab == w) {
						got, found = r.At, true
					}
				}
				if !found {
					t.Fatalf("equip %d: no displaced record in %q (got %+v)", i, w, got)
				}
			}
			if n := d.live("previously worn"); n != 3 {
				t.Fatalf("previously worn records: %d", n)
			}
		})
	}
}

// With tabs on the item-count capacity is not the room check: an old vault over its count still takes a player's item
// (the shelf is the net).
func TestVaultRoomWithTabs(t *testing.T) {
	d := directRig(t, "sorceress")
	d.cap = 1
	d.add(1, "cap", "x")
	if vaultRoom(d.st, 0) >= 1 {
		t.Fatal("tabs off: a full count vault must report no room")
	}
	d.tabsOn(t)
	if vaultRoom(d.st, 0) < 1 {
		t.Fatal("tabs on: the shelf takes it, room must be positive")
	}
}
