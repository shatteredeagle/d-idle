package main

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/invdesk"
	"d2lod-bot/internal/vault"
)

// Twin safety on the hero side (cards twinsafe and tabwire): an unmarked backpack unit is the bot's own; a marked one, a
// worn one, one the snapshot does not list and any unit without a desk are the player's. Two classes.
func TestEquipHandBotOwned(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		snap := packSnap(class, 11, 12)
		snap.Inventory.Items = append(snap.Inventory.Items, d2.Unit{ID: 13, Type: d2.TypeItem, Item: &d2.Item{Where: d2.ContEquipment}})
		ref := &runnerRef{}
		h := equipHand{ref: ref, e: &env.Env{Read: freshReader{s: snap}}, snap: func() *d2.Snapshot { return snap }}
		if h.BotOwned(11) {
			t.Fatalf("%v: without a desk nothing is the bot's (rule of doubt)", class)
		}
		desk, err := invdesk.New(invdesk.Config{Snap: ref.deskSnap})
		if err != nil {
			t.Fatal(err)
		}
		ref.inv = desk
		release := ref.holdSnap(snap)
		if err := desk.SetMark(12, invdesk.MarkKeep); err != nil {
			t.Fatal(err)
		}
		release()
		for unit, want := range map[int]bool{11: true, 12: false, 13: false, 99: false, 0: false} {
			if got := h.BotOwned(unit); got != want {
				t.Errorf("%v: BotOwned(%d) = %v, want %v", class, unit, got, want)
			}
		}
	}
}

// The store of the process takes its starting tabs and stackable types from data/vault/tabs.json.
func TestVaultHomeUsesTheTabsTable(t *testing.T) {
	h := &vaultHome{root: t.TempDir()}
	h.setTabs(func() bool { return true })
	st, err := h.Open("hero")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tabs := st.Tabs()
	if len(tabs) != 4 || tabs[0].ID != vault.MainTab || tabs[0].Name != "Main" || tabs[1].ID != "t1" || tabs[0].Cols != 8 || tabs[0].Rows != 12 {
		t.Fatalf("tabs %+v", tabs)
	}
}
