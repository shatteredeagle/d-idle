package town_test

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// Card beltlift (fbrecover review L4, V in logs, not traced): the worn belt left and returned to slot 8 repeatedly during
// chores. On a backend where a click on the belt rectangle lifts the worn belt (sim BeltSlotLifts, d2d) one belt chore
// must lift it at most once and put it back once: a lift is a click on the belt rectangle with an empty cursor, the put
// back the next click on it, so at most two clicks land on the rectangle. A retry loop would show as more.
func TestBeltChoreLiftsTheWornBeltOnce(t *testing.T) {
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
			chore := func() {
				if _, err := r.T.FillBelt(context.Background()); err != nil {
					t.Logf("fill: %v", err)
				}
			}
			chore()
			rect, ok := r.W.Lay.Slots["belt"]
			if !ok {
				t.Fatal("no belt slot in the layout")
			}
			onBelt := 0
			for _, c := range r.W.Clicks[n0:] {
				var b string
				var x, y int
				if _, err := fmt.Sscanf(c, "%s %d,%d", &b, &x, &y); err != nil {
					t.Fatalf("click %q: %v", c, err)
				}
				if x >= rect.L && x < rect.R && y >= rect.T && y < rect.B {
					onBelt++
				}
			}
			t.Logf("clicks on the belt rectangle in one chore: %d", onBelt)
			if onBelt == 0 {
				t.Fatal("the chore never clicked the belt rectangle, the test pins nothing")
			}
			if onBelt > 2 {
				t.Fatalf("%d clicks on the belt rectangle: the worn belt was lifted more than once", onBelt)
			}
			// the repeat visit is the evidence for the card result, not asserted: a chore that lifts the belt again is L4
			n1 := len(r.W.Clicks)
			chore()
			t.Logf("second chore adds %d clicks in all", len(r.W.Clicks)-n1)
			if s := mustSnap(t, r); s.Inventory.Cursor != nil || s.Inventory.Equipped(d2.BodyBelt) == nil {
				t.Fatal("the worn belt is not back in its slot")
			}
		})
	}
}
