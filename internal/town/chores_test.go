package town_test

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// repairgold (RG6186): the automatic repair leaves the gold of the portal scroll the hero does not carry; a hero with a
// scroll, or with gold for both, repairs as before. The reserve is resource KitTPGold (data), both classes.
func TestRepairLeavesTheScrollGold(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r, _ := gated(t, class, "")
		est, err := r.T.RepairEstimateForTest()
		if err != nil || est <= 0 {
			t.Fatalf("%v: estimate %d %v", class, est, err)
		}
		kit := r.Env.Tune.Resource.KitTPGold
		for _, c := range []struct {
			name   string
			scroll bool
			gold   int
			want   bool
		}{
			{"no scroll, gold short by one", false, est + kit - 1, false},
			{"no scroll, gold for both", false, est + kit, true},
			{"scroll in the pack, gold for the repair", true, est, true},
		} {
			r, _ := gated(t, class, "")
			for i := 0; i < len(r.W.Items); i++ {
				if b := r.W.Items[i]; b.Item.Where == d2.ContInventory && (countCode(r, "tsc")+countCode(r, "tbk") > 0) {
					// the rig's pack may hold a scroll or tome: the case sets it explicitly below
					r.W.Items = append(r.W.Items[:i], r.W.Items[i+1:]...)
					i--
				}
			}
			if c.scroll {
				r.W.Add("tsc", d2.ContInventory, 9, 3)
			}
			r.W.Player.Gold = c.gold
			rep, err := r.T.Chores(t.Context(), townPlan())
			if err != nil {
				t.Fatalf("%v %s: %v", class, c.name, err)
			}
			if rep.Repaired != c.want {
				t.Errorf("%v %s: repaired %v, want %v (gold %d, estimate %d)", class, c.name, rep.Repaired, c.want, c.gold, est)
			}
		}
	}
}
