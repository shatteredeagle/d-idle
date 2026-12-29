package watch

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/invdesk"
	stat "d2lod-bot/internal/status"
)

// Shape golden, batch 7 (card invgolden): GET /api/inventory built by the REAL invdesk.Desk view (ViewSchema 10), not a
// fake. cmd/d2bot's invAdapter only forwards View(), so the desk is bound here through the same one-line forward. The
// fixture reaches: tip, base, sell, a sell mark, a pin, a queued equip request, the backpack, stash and equipment lists.
// Not reached (U): merc, sets, identify, stashOps, instant, cube, belt items, req/usable, noWear* reasons; those need
// services the real bot wires (town, leveler, merc reader) and appear only on a live bot.

type wg7Equip struct{}

func (wg7Equip) CheckPlayerEquip(s *d2.Snapshot, id uint32, body int) (string, error) {
	return "sword", nil
}
func (wg7Equip) PlayerEquip(ctx context.Context, id uint32, body int) error { return nil }

// wg7Desk forwards View only; the embedded fakeInv covers the rest of the InvDesk interface.
type wg7Desk struct {
	fakeInv
	d *invdesk.Desk
}

func (w wg7Desk) View() any { return w.d.View() }

func TestContractShapeInventoryView(t *testing.T) {
	snap := &d2.Snapshot{Player: &d2.Player{Class: d2.Paladin, Area: 1}, Inventory: &d2.Inventory{Items: []d2.Unit{
		{ID: 1, Class: 10, Item: &d2.Item{Where: d2.ContInventory, Quality: 4, ILvl: 5}},
		{ID: 2, Class: 11, Item: &d2.Item{Where: d2.ContInventory, Quality: 2}},
		{ID: 3, Class: 12, Item: &d2.Item{Where: d2.ContStash}},
		{ID: 5, Class: 13, Item: &d2.Item{Where: d2.ContEquipment, Body: d2.BodyTorso}},
	}}}
	base := &stat.ItemBase{Name: "Short Sword", MinDam: 2, MaxDam: 7, ReqStr: 20}
	desk, err := invdesk.New(invdesk.Config{
		Path: filepath.Join(t.TempDir(), invdesk.StateFile),
		Snap: func() *d2.Snapshot { return snap },
		Inventory: func() stat.InventoryData {
			return stat.InventoryData{
				Gold:      1234,
				StashGold: 50,
				Inventory: []stat.Item{
					{ID: 1, Code: "ssd", Name: "Blade", Quality: "magic", Identified: true, Sell: 40, Tip: []string{"Blade", "Short Sword"}, Base: base, W: 1, H: 3},
					{ID: 2, Code: "wnd", Quality: "normal", Identified: true, W: 1, H: 2, X: 1},
				},
				Stash:     []stat.Item{{ID: 3, Code: "rin", Quality: "rare", Identified: true, W: 1, H: 1}},
				Belt:      []stat.Item{{ID: 6, Code: "hp1", Kind: "potion", Quality: "normal", Identified: true, W: 1, H: 1}},
				Equipment: map[string]*stat.Item{"torso": {ID: 5, Code: "qui", Quality: "normal", Identified: true, W: 2, H: 3}},
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	desk.SetEquipper(wg7Equip{})
	if err := desk.SetMark(2, "sell"); err != nil {
		t.Fatal(err)
	}
	if err := desk.PinSlot("torso", 5, "Quilted Armor"); err != nil {
		t.Fatal(err)
	}
	if _, err := desk.RequestEquip(1, "rhand"); err != nil {
		t.Fatal(err)
	}
	api := NewInvAPI()
	api.Bind(&wg7Desk{d: desk})
	w := httptest.NewRecorder()
	api.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/inventory", nil))
	if w.Code != 200 {
		t.Fatalf("GET /api/inventory: %d %s", w.Code, w.Body)
	}
	checkShape(t, "app-inventory", w.Body.Bytes())
}
