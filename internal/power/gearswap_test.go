package power

import "testing"

func swapPack() Pack {
	mon := func(r bool) Mon { return Mon{Life: 60, Def: 30, ToHit: 100, Dmg: 14, Ranged: r} }
	return Pack{MLvl: 8, Mons: []Mon{mon(false), mon(false), mon(true)}}
}

// A better piece raises the margin, a worse one lowers it, the same piece is 0; Paladin (bruiser, weapon branch) and
// Sorceress (caster, measured dps).
func TestSwapMargin(t *testing.T) {
	m := model(t)
	for _, c := range []struct {
		name       string
		h          Hero
		arch       string
		worn, good GearDelta
	}{
		{"paladin", paladin(), "bruiser", GearDelta{Life: 10, Defence: 20, DmgMin: 3, DmgMax: 6}, GearDelta{Life: 40, Defence: 60, Resist: [4]int{20, 0, 0, 0}, DmgMin: 8, DmgMax: 16}},
		{"sorceress", sorceress(), "caster", GearDelta{Life: 5, Defence: 10}, GearDelta{Life: 30, Defence: 40, Resist: [4]int{15, 15, 15, 0}}},
	} {
		a := arch(t, m, c.arch)
		got := func(out, in GearDelta) float64 {
			v, err := m.SwapMargin(c.h, a, swapPack(), out, in)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		if v := got(c.worn, c.worn); v != 0 {
			t.Errorf("%s: same piece %v, want 0", c.name, v)
		}
		if v := got(c.worn, c.good); v <= 0 {
			t.Errorf("%s: better piece %v, want > 0", c.name, v)
		}
		if v := got(c.good, c.worn); v >= 0 {
			t.Errorf("%s: worse piece %v, want < 0", c.name, v)
		}
	}
}

func TestSwapMarginErrors(t *testing.T) {
	m := model(t)
	a := arch(t, m, "bruiser")
	h := paladin()
	if _, err := m.SwapMargin(Hero{Class: "Paladin"}, a, swapPack(), GearDelta{}, GearDelta{}); err == nil {
		t.Error("unread life must be an error")
	}
	if _, err := m.SwapMargin(h, a, swapPack(), GearDelta{Life: 1000}, GearDelta{}); err == nil {
		t.Error("a swap that leaves no life must be an error")
	}
}
