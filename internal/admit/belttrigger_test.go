package admit

import "testing"

// Treatment town.beltTrigger: the road kit and the kit floor tiers stop refusing on counts; an empty belt is refused
// only for a hero that could buy a potion. Off, the table is unchanged.
func TestBeltTriggerRows(t *testing.T) {
	rs := mustRows(t)
	for _, arch := range []string{"melee", "caster"} {
		v := hero(arch)
		v.InTown, v.Area, v.Healing, v.Level = false, bloodMoor, 1, 12
		for _, a := range []int{stonyField, darkWood, caveL1} {
			v.BeltTrigger = true
			on := rs.MayEnter(v, a, Level)
			v.BeltTrigger = false
			if on.Refused && on.Need == NeedPotions {
				t.Errorf("%s area %d: treatment still refuses on a count: %+v", arch, a, on)
			}
		}
		v.BeltTrigger = true
		if v.lacksHealing(4) {
			t.Errorf("%s: one potion is not a lack under the trigger", arch)
		}
		v.Healing, v.Gold = 0, 600
		if !v.lacksHealing(4) {
			t.Errorf("%s: no potion, gold 600 clvl 12 must lack", arch)
		}
		v.Gold = 400
		if v.lacksHealing(4) {
			t.Errorf("%s: gold 400 cannot buy, no hold", arch)
		}
		v.BeltTrigger, v.Healing = false, 3
		if !v.lacksHealing(4) {
			t.Errorf("%s: off, 3 < 4 must lack (unchanged)", arch)
		}
	}
}
