package power

import "fmt"

// GearDelta is what one worn piece adds to a Hero, in the model's units (the same fields HeroFromPlayer fills from the
// player's totals, so a piece is the part of those totals it accounts for). Weapon damage is the base with enhanced
// damage folded in, as Hero.DmgMin and DmgMax are.
type GearDelta struct {
	Life, Mana, Defence, BlockPct int
	Resist                        [4]int // fire, cold, lightning, poison
	DmgMin, DmgMax, DmgPct        int
}

// Swap returns h with the piece out taken off and the piece in put on. A hero field that would go negative stays 0 (a
// piece cannot take more than the hero has); the quality map is shared, not copied, because Swap never writes it.
func (h Hero) Swap(out, in GearDelta) Hero {
	add := func(v *int, o, i int) { *v = max(0, *v-o+i) }
	add(&h.MaxLife, out.Life, in.Life)
	add(&h.MaxMana, out.Mana, in.Mana)
	add(&h.Defence, out.Defence, in.Defence)
	add(&h.BlockPct, out.BlockPct, in.BlockPct)
	for i := range h.Resist {
		h.Resist[i] = h.Resist[i] - out.Resist[i] + in.Resist[i]
	}
	if h.DmgMax > 0 || in.DmgMax > 0 { // an unread weapon (0) stays unread unless the new piece brings damage
		add(&h.DmgMin, out.DmgMin, in.DmgMin)
		add(&h.DmgMax, out.DmgMax, in.DmgMax)
		add(&h.DmgPct, out.DmgPct, in.DmgPct)
	}
	return h
}

// SwapMargin is the margin change when the worn piece out is replaced by in: Best of the hero with the new piece minus
// Best of the hero as it is (h wears out). Positive: the new piece makes the encounter safer. The error names a hero or
// archetype Margin cannot use, or a swap that would leave no max life.
func (m *Model) SwapMargin(h Hero, arch *Archetype, pk Pack, out, in GearDelta) (float64, error) {
	base, err := m.Margin(h, arch, pk)
	if err != nil {
		return 0, err
	}
	nh := h.Swap(out, in)
	if nh.MaxLife <= 0 {
		return 0, fmt.Errorf("power: swap leaves hero %q with no max life", h.Class)
	}
	with, err := m.Margin(nh, arch, pk)
	if err != nil {
		return 0, err
	}
	return with.Best - base.Best, nil
}
