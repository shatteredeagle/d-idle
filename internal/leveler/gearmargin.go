package leveler

import (
	"fmt"

	"d2lod-bot/internal/gearscore"
	"d2lod-bot/internal/power"
)

// powerMargin is the internal/power implementation of gearscore.MarginProvider (card gsmargin). base is the hero as
// read, wearing the pieces being compared; arch and pk are the build's archetype and the reference pack. Nothing
// consumes it yet. U: elemental damage, leech, skills and speed stats of an item are not in power's Hero and count 0.
type powerMargin struct {
	m    *power.Model
	base power.Hero
	arch *power.Archetype
	pk   power.Pack
}

var _ gearscore.MarginProvider = (*powerMargin)(nil)

func newPowerMargin(m *power.Model, base power.Hero, arch *power.Archetype, pk power.Pack) (*powerMargin, error) {
	if m == nil || arch == nil {
		return nil, fmt.Errorf("leveler: power margin needs a model and an archetype")
	}
	return &powerMargin{m: m, base: base, arch: arch, pk: pk}, nil
}

// gearDeltaOf maps a scorer item to the model's units. A weapon's base damage (AvgDamage) is the base for min and max.
func gearDeltaOf(it *gearscore.Item) power.GearDelta {
	if it == nil {
		return power.GearDelta{}
	}
	avg := int(it.AvgDamage)
	d := power.GearDelta{Life: it.Life, Mana: it.Mana, Defence: it.Defense, BlockPct: it.Block, Resist: it.Resist}
	if avg > 0 || it.MaxDmg > 0 {
		d.DmgMin, d.DmgMax = avg+it.MinDmg, avg+it.MaxDmg
	}
	return d
}

func (p *powerMargin) ItemMargin(h gearscore.Hero, it gearscore.Item, worn *gearscore.Item) (float64, error) {
	if h.Class != "" && h.Class != p.base.Class {
		return 0, fmt.Errorf("leveler: power margin: hero class %q, margin built for %q", h.Class, p.base.Class)
	}
	return p.m.SwapMargin(p.base, p.arch, p.pk, gearDeltaOf(worn), gearDeltaOf(&it))
}
