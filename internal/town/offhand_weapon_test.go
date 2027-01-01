package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// barbdual2: the leveler puts a second weapon in the off hand (Double Swing); town's found-gear rule then re-wore the
// pack shield, because a sword scores no armor. A weapon in the off hand stays, for a melee class of either build.
func TestEquipFoundKeepsWeaponInOffhand(t *testing.T) {
	for _, cls := range []d2.Class{d2.Barbarian, d2.Assassin} {
		geartest.Need(t)
		r := earlyRig(t, cls, 12)
		r.W.Player.Strength, r.W.Player.Dexterity = 80, 80
		main := r.W.Add("scp", d2.ContEquipment, 0, 0)
		main.Item.Body = d2.BodyRHand
		r.W.Items[len(r.W.Items)-1] = main
		off := r.W.Add("ssd", d2.ContEquipment, 0, 0)
		off.Item.Body = d2.BodyLHand
		r.W.Items[len(r.W.Items)-1] = off
		r.W.Add("sml", d2.ContInventory, 0, 0) // Small Shield
		done, _ := r.T.EquipFound(context.Background())
		s, _ := r.W.Snapshot()
		if u := s.Inventory.Equipped(d2.BodyLHand); u == nil || u.ID != off.ID {
			t.Errorf("class %v: off hand changed (done %v, worn %+v)", cls, done, u)
		}
	}
}
