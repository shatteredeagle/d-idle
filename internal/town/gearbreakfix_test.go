package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
	"d2lod-bot/internal/town/panel"
)

// gearbreak (docs/research/gearbreak.md on agent/gearbreak): a Repair All press that changed nothing with a purse
// below what the last full repair cost lacked gold; it must not count the worn items as refused by the smith, and the
// chore stays latched until the purse grew. Two classes.
func TestGearbreakShortPurseIsNotARefusal(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		r := audit(t, 5000, 1, true)
		r.W.Player.Class = cls
		r.W.Add("tsc", d2.ContInventory, 9, 3)
		wear := func(dur int) {
			for _, u := range r.W.Items {
				if u.Item.Where == d2.ContEquipment {
					r.W.Stats[u.Addr] = d2.Stats{72: int32(dur), 73: 100}
				}
			}
		}
		wear(0)
		r.W.RepairBtn = town.RepairAll
		visit := func() (ran bool) {
			rep, err := r.T.Chores(context.Background(), town.ChorePlan{Repair: true})
			if err != nil {
				t.Fatal(err)
			}
			for _, st := range rep.Steps {
				ran = ran || st.Name == "repair" && st.Ran
			}
			return ran
		}
		g := r.W.Player.Gold
		visit() // a confirmed repair: the price the smith took is learned
		price := g - r.W.Player.Gold
		if price < 20 {
			t.Skipf("%v: the rig repairs for %d", cls, price)
		}
		wear(10) // less damage: the estimate is below the purse, the last price is above it
		r.W.RepairBtn = panel.Pt{}
		r.W.Player.Gold = price - 1
		attempts := 0
		for v := 1; v <= 3; v++ {
			if v == 3 {
				r.W.Player.Gold += price // past the purse of the failed press, and past the last price
			}
			if visit() {
				attempts++
			}
			if n := r.T.UnrepairableForTest(); (v < 3) != (n == 0) {
				t.Fatalf("class %v visit %d: %d worn items counted as refused (short purse before visit 3 only)", cls, v, n)
			}
		}
		if attempts != 2 { // visits 1 and 3; visit 2 stays latched at the same purse
			t.Fatalf("class %v: %d repair presses, want 2", cls, attempts)
		}
	}
}

// A due repair holds the shop's spend back by its estimate; nothing is held when the gear is whole.
func TestGearbreakDueRepairHoldsTheShopBack(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		r := audit(t, 5000, 20, true)
		r.W.Player.Class = cls
		s, _ := r.W.Snapshot()
		if h := r.T.RepairHoldForTest(s); h != 0 {
			t.Fatalf("class %v: whole gear holds %d", cls, h)
		}
		for _, u := range r.W.Items {
			if u.Item.Where == d2.ContEquipment {
				r.W.Stats[u.Addr] = d2.Stats{72: 2, 73: 100}
			}
		}
		s, _ = r.W.Snapshot()
		want := r.T.RepairEstimate(s)
		if want <= 0 {
			t.Fatalf("class %v: no estimate for damaged gear", cls)
		}
		if h := r.T.RepairHoldForTest(s); h < want {
			t.Fatalf("class %v: hold %d below the estimate %d", cls, h, want)
		}
	}
}
