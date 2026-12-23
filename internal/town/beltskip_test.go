package town_test

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// Card beltskip (follow-on of beltlift): a click that lifted the worn belt (sim BeltSlotLifts, d2d) is remembered (backend-wide: every box shares one rectangle) and
// not clicked again in later chores. The first chore is unchanged (lift and put back, at most two clicks on the belt
// rectangle); a second FillBelt adds no click on it.
func TestBeltChoreSkipsAUnitThatLiftedTheWornBelt(t *testing.T) {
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
			rect, ok := r.W.Lay.Slots["belt"]
			if !ok {
				t.Fatal("no belt slot in the layout")
			}
			onBelt := func(from int) int {
				n := 0
				for _, c := range r.W.Clicks[from:] {
					var b string
					var x, y int
					if _, err := fmt.Sscanf(c, "%s %d,%d", &b, &x, &y); err != nil {
						t.Fatalf("click %q: %v", c, err)
					}
					if x >= rect.L && x < rect.R && y >= rect.T && y < rect.B {
						n++
					}
				}
				return n
			}
			n0 := len(r.W.Clicks)
			if _, err := r.T.FillBelt(context.Background()); err != nil {
				t.Logf("fill: %v", err)
			}
			if first := onBelt(n0); first == 0 || first > 2 {
				t.Fatalf("first chore: %d clicks on the belt rectangle, want 1 or 2 (unchanged)", first)
			}
			n1 := len(r.W.Clicks)
			if _, err := r.T.FillBelt(context.Background()); err != nil {
				t.Logf("fill: %v", err)
			}
			if again := onBelt(n1); again != 0 {
				t.Fatalf("second chore: %d clicks on the belt rectangle, want 0 (unit already known)", again)
			}
			// a new game: the runner calls ForgetBelt, the next chore tries the belt rectangle again
			r.T.ForgetBelt()
			n2 := len(r.W.Clicks)
			if _, err := r.T.FillBelt(context.Background()); err != nil {
				t.Logf("fill: %v", err)
			}
			if third := onBelt(n2); third == 0 || third > 2 {
				t.Fatalf("chore after ForgetBelt: %d clicks on the belt rectangle, want 1 or 2", third)
			}
			if s := mustSnap(t, r); s.Inventory.Cursor != nil || s.Inventory.Equipped(d2.BodyBelt) == nil {
				t.Fatal("the worn belt is not back in its slot")
			}
		})
	}
}
