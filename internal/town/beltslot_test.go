package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// Card sorcearned: in d2d a click on the paper-doll belt slot lifts the worn belt, not a belt potion. The belt grade swap
// clicked it, the Sash went to the cursor, the pack was full and the hero walked off with an item it could not clear (lab
// run level.fresh-andariel-sorc-a seed 2712). The visit must end with the belt worn and the cursor empty, for a Sorceress
// and a Paladin.
func TestBeltGradeKeepsTheWornBelt(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(cls.String(), func(t *testing.T) {
			r := newRig(t)
			dressed(r.W)
			r.W.BeltSlotLifts = true
			r.W.BeltRows = 2
			r.W.Player.Class = cls
			r.W.Player.Level = 22
			r.W.Add("lbl", d2.ContEquipment, 0, 0).Item.Body = d2.BodyBelt
			for row := 0; row < 2; row++ {
				r.W.Add("hp1", d2.ContBelt, 0, row)
				r.W.Add("hp1", d2.ContBelt, 1, row)
				r.W.Add("mp1", d2.ContBelt, 2, row)
				r.W.Add("mp1", d2.ContBelt, 3, row)
			}
			addPack(r, "hp2", 2)
			n0 := len(r.W.Clicks)
			if _, err := r.T.FillBelt(context.Background()); err != nil {
				t.Logf("fill: %v", err)
			}
			if len(r.W.Clicks) == n0 {
				t.Fatal("the visit did not try the belt grade swap")
			}
			s := mustSnap(t, r)
			if s.Inventory.Cursor != nil {
				t.Fatalf("cursor holds item %d after the visit", s.Inventory.Cursor.ID)
			}
			if s.Inventory.Equipped(d2.BodyBelt) == nil {
				t.Fatal("the worn belt was lifted and not put back")
			}
		})
	}
}
