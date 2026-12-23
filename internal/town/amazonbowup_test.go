package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// bowRig is the early rig with a hero wearing worn (an equipped base code) and carrying the pack bases.
func bowRig(t *testing.T, cls d2.Class, worn string, pack ...string) (*rig, d2.Unit) {
	geartest.Need(t)
	r := earlyRig(t, cls, 10)
	r.W.Player.Strength, r.W.Player.Dexterity = 60, 60
	w := r.W.Add(worn, d2.ContEquipment, 0, 0)
	w.Item.Body = d2.BodyRHand
	r.W.Items[len(r.W.Items)-1] = w
	for i, c := range pack {
		r.W.Add(c, d2.ContInventory, i*2, 0)
	}
	return r, w
}

func wornWeapon(r *rig) *d2.Unit {
	s, _ := r.W.Snapshot()
	return s.Inventory.Equipped(d2.BodyRHand)
}

// amazonbowup (probe amazonboss2 finding 1): a worn Short Bow (dmg 1-4) stayed from clvl 3 to 19 because town skipped a
// filled weapon slot and the leveler never swaps a worn launcher. A better bow of the same ammo family is now worn.
func TestEquipFoundUpgradesWornLauncher(t *testing.T) {
	r, _ := bowRig(t, d2.Amazon, "sbw", "hbw")
	done, err := r.T.EquipFound(context.Background())
	if err != nil || len(done) != 1 {
		t.Fatalf("done %v err %v", done, err)
	}
	if w := wornWeapon(r); w == nil || w.Class != codeClass(r, "hbw") {
		t.Fatalf("worn %+v, want the Hunter's Bow", w)
	}
}

// The rule is the worn base, not the class: crossbow bolts are another ammo family, a plain Short Bow is no gain over
// a Short Bow, and a hero wearing a melee weapon (Paladin; an Amazon with a Scepter) takes no bow here.
func TestEquipFoundLauncherUpgradeNeedsSameFamilyAndGain(t *testing.T) {
	for _, tc := range []struct {
		name string
		cls  d2.Class
		worn string
		pack []string
	}{
		{"crossbow over a bow", d2.Amazon, "sbw", []string{"lxb"}},
		{"equal bow", d2.Amazon, "sbw", []string{"sbw"}},
		{"worse bow", d2.Amazon, "hbw", []string{"sbw"}},
		{"paladin melee", d2.Paladin, "ssd", []string{"hbw"}},
		{"amazon scepter", d2.Amazon, "scp", []string{"hbw"}},
	} {
		r, w := bowRig(t, tc.cls, tc.worn, tc.pack...)
		done, _ := r.T.EquipFound(context.Background())
		if got := wornWeapon(r); got == nil || got.ID != w.ID {
			t.Errorf("%s: weapon changed (done %v, worn %+v)", tc.name, done, got)
		}
	}
}
