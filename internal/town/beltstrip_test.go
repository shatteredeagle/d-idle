package town_test

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town/panel"
)

// Card beltstrip (decomp q1 note 2026-12-26, V read of game.exe): a belt potion is lifted from its box in the HUD belt strip;
// the paper-doll belt slot lifts the worn belt. town.beltStripClick 1 clicks the strip, 0 keeps the slot rectangle.
func TestBeltStripClick(t *testing.T) {
	geartest.Need(t)
	slotClicks := map[string]int{} // knob 0 runs first: the clicks on the paper-doll slot it makes are the bound for knob 1
	for _, tc := range []struct {
		belt  string
		boxes int
	}{{"lbl", 8}, {"uhc", 16}} {
		for _, knob := range []int{0, 1} {
			t.Run(fmt.Sprintf("%s/knob%d", tc.belt, knob), func(t *testing.T) {
				r := newRig(t)
				dressed(r.W)
				r.Env.Tune.Town.BeltStripClick = knob
				r.W.BeltSlotLifts = true
				r.W.BeltStrip = true
				r.W.BeltRows = tc.boxes / 4
				r.W.Player.Level = 22
				r.W.Add(tc.belt, d2.ContEquipment, 0, 0).Item.Body = d2.BodyBelt
				if bl := r.W.DB.BeltByIndex(r.W.DB.ItemByCode(tc.belt).BeltIndex); bl == nil || bl.Slots != tc.boxes {
					t.Fatalf("belt %s: belts.txt row %+v, want %d boxes", tc.belt, bl, tc.boxes)
				}
				for row := 0; row < tc.boxes/4; row++ {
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
				strip := panel.BeltStrip(r.W.Lay.Screen)
				slot := r.W.Lay.Slots["belt"]
				inStrip, inSlot := 0, 0
				for _, c := range r.W.Clicks[n0:] {
					var b string
					var x, y int
					if _, err := fmt.Sscanf(c, "%s %d,%d", &b, &x, &y); err != nil {
						t.Fatalf("click %q: %v", c, err)
					}
					p := panel.Pt{X: x, Y: y}
					if strip.Contains(p) {
						inStrip++
					}
					if slot.Contains(p) {
						inSlot++
					}
				}
				t.Logf("clicks in the strip %d, in the paper-doll belt slot %d", inStrip, inSlot)
				if knob == 0 {
					slotClicks[tc.belt] = inSlot
				}
				if knob == 0 && (inStrip != 0 || inSlot == 0) {
					t.Fatalf("knob 0 must keep the slot rectangle click: strip %d slot %d", inStrip, inSlot)
				}
				if knob == 1 {
					if inStrip == 0 {
						t.Fatal("knob 1 never clicked the belt strip, the test pins nothing")
					}
					// the fill's own drag onto the belt slot (an autobelt put) still lands there; only the lift click moved
					if inSlot >= slotClicks[tc.belt] {
						t.Fatalf("knob 1 clicked the paper-doll belt slot %d times, knob 0 %d", inSlot, slotClicks[tc.belt])
					}
					if s := mustSnap(t, r); s.Inventory.Cursor != nil || s.Inventory.Equipped(d2.BodyBelt) == nil {
						t.Fatal("the worn belt is not back in its slot")
					}
				}
			})
		}
	}
}
