package town_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// drinkInput is the d2d input of the belt repair: a belt put plus a belt drink that takes the front (lowest) potion of a
// column; a click on the belt rectangle lifts the worn belt (World.BeltSlotLifts), never a potion.
type drinkInput struct {
	*putInput
	drinks []int
}

func (d *drinkInput) BeltDrink(col int) error {
	d.drinks = append(d.drinks, col)
	best := -1
	for i, u := range d.r.W.Items {
		if u.Item.Where == d2.ContBelt && u.Item.GX == col && (best < 0 || u.Item.GY < d.r.W.Items[best].Item.GY) {
			best = i
		}
	}
	if best < 0 {
		return nil
	}
	d.r.W.Items = append(d.r.W.Items[:best], d.r.W.Items[best+1:]...)
	return nil
}

// Card beltmp (probe mana-trip-buys-2026-12-21): a 12-slot belt with healing in three columns (one holds a single
// potion), rejuvenation in the fourth, mana only in the pack. The click on the belt rectangle lifted the worn belt on
// every repair (belt hp=6 mp=0 rv=2, "did not lift Minor Healing Potion"), so a caster never got a mana column. The
// repair now drinks the one-potion surplus column out and the fill puts mana in. A Paladin whose plan keeps three
// healing columns is left alone.
func TestBeltRepairDrinksSurplusColumnForMana(t *testing.T) {
	geartest.Need(t)
	for _, tc := range []struct {
		name  string
		class d2.Class
		level int
		fix   bool
	}{
		{"sorceress", d2.Sorceress, 35, true},
		{"paladin", d2.Paladin, 20, false}, // its plan keeps three healing columns below clvl 31: nothing to give up
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, pi := d2dRig(t)
			di := &drinkInput{putInput: pi}
			r.Env.In = di
			dressed(r.W)
			r.W.BeltSlotLifts = true
			r.W.BeltRows = 3
			r.W.Player.Class = tc.class
			r.W.Player.Level = tc.level
			for row := 0; row < 3; row++ {
				r.W.Add("hp1", d2.ContBelt, 0, row)
				r.W.Add("hp1", d2.ContBelt, 1, row)
			}
			r.W.Add("rvs", d2.ContBelt, 2, 0)
			r.W.Add("rvs", d2.ContBelt, 2, 1)
			r.W.Add("hp1", d2.ContBelt, 3, 0)
			addPack(r, "mp1", 4)
			n0 := len(r.W.Clicks)
			rep, err := r.T.FillBelt(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(r.W.Clicks) != n0 || mustSnap(t, r).Inventory.Cursor != nil {
				t.Errorf("the belt rectangle was clicked (%d clicks)", len(r.W.Clicks)-n0)
			}
			mp := 0
			for _, c := range beltBoxes(r) {
				if strings.HasPrefix(c, "mp") {
					mp++
				}
			}
			if tc.fix {
				if len(di.drinks) != 1 || di.drinks[0] != 3 || rep.Repaired != 1 || mp == 0 {
					t.Fatalf("drinks %v repaired %d mana in belt %d: %v", di.drinks, rep.Repaired, mp, beltBoxes(r))
				}
				// a second visit changes nothing
				if rep2, err := r.T.FillBelt(context.Background()); err != nil || rep2.Moved != 0 || rep2.Repaired != 0 || len(di.drinks) != 1 {
					t.Errorf("second visit: %+v err %v drinks %v", rep2, err, di.drinks)
				}
				return
			}
			if len(di.drinks) != 0 || rep.Repaired != 0 {
				t.Errorf("paladin belt was touched: drinks %v repaired %d", di.drinks, rep.Repaired)
			}
		})
	}
}
