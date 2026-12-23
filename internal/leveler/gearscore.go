package leveler

import (
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gearscore"
)

// Gear score equip (card slgear, knob leveler.gearScore, default 0). With the knob on, gearState and the shop's stock
// are rated by internal/gearscore instead of scoreOf: ChooseGear, its margin and every other rule stay as they are,
// only the number changes. Weights are data (internal/gearscore/weights.json). Items the score cannot read (stat list
// not identified) are rated from their base alone: defense of armor, damage of weapons, belt columns. U: the margin
// constants were tuned for scoreOf; they are kept unchanged for this experiment.

func (l *Leveler) gearScoreOn() bool {
	return l.e != nil && l.e.Tune != nil && l.e.Tune.Leveler.GearScore > 0
}

var bodyGearSlot = map[int]string{
	d2.BodyHead: "head", d2.BodyNeck: "amulet", d2.BodyTorso: "body", d2.BodyRHand: "weapon", d2.BodyLHand: "shield",
	d2.BodyRRing: "ring", d2.BodyLRing: "ring", d2.BodyBelt: "belt", d2.BodyFeet: "boots", d2.BodyGloves: "gloves",
}

// gearItem converts a candidate to the scorer's item for body location slot; ok is false for what it cannot rate.
func (l *Leveler) gearItem(c Cand, slot int) (gearscore.Item, bool) {
	name, ok := bodyGearSlot[slot]
	u := c.Unit
	if !ok || u.Item == nil || l.e.Data == nil || u.Class < 0 || u.Class >= len(l.e.Data.Items) {
		return gearscore.Item{}, false
	}
	b := l.e.Data.Items[u.Class]
	it := gearscore.Item{Slot: name, ReqLvl: c.Req.Lvl, ReqStr: c.Req.Str, ReqDex: c.Req.Dex, Runeword: u.Item.Flags&d2.FlagRuneword != 0}
	ident := u.Item.Identified() && c.st != nil
	if b.Kind == data.KindArmor {
		it.Defense = (b.MinAC + b.MaxAC) / 2
		if ident && c.st.Has(stDefence) {
			it.Defense = int(c.st.Get(stDefence))
		}
		if name == "belt" {
			if bl := l.e.Data.BeltByIndex(b.BeltIndex); bl != nil {
				it.BeltColumns = bl.Slots / 4
			}
		}
	}
	if b.Kind == data.KindWeapon {
		it.AvgDamage = float64(b.MinDam+b.MaxDam) / 2
		if b.TwoHanded {
			it.AvgDamage = float64(b.TwoMinDam+b.TwoMaxDam) / 2
		}
	}
	if ident {
		it.Life, it.Mana = int(c.st.Get(stMaxLife))/256, int(c.st.Get(stMaxMana))/256
		it.Resist = [4]int{int(c.st.Get(stFireRes)), int(c.st.Get(stColdRes)), int(c.st.Get(stLightRes)), int(c.st.Get(stPoisRes))}
	}
	return it, true
}

func heroOf(p *d2.Player) gearscore.Hero {
	mr := min(p.MaxResist.Fire, p.MaxResist.Cold, p.MaxResist.Lightning, p.MaxResist.Poison)
	return gearscore.Hero{Class: p.Class.String(), Level: p.Level, Str: p.Strength, Dex: p.Dexterity, Difficulty: int(p.Difficulty),
		Resist: [4]int{p.Resist.Fire, p.Resist.Cold, p.Resist.Lightning, p.Resist.Poison}, MaxResBonus: mr}
}

// rescoreGear replaces Score of the worn items (eq, rated as what the slot adds on top of the rest of the gear) and of
// cands (rated as replacing what is worn in their first slot) with the gear score. A pinned slot keeps its score, an
// item the weights cannot read keeps scoreOf. A class the weights do not know is an error naming it (build flexibility:
// no silent fallback); on an error the scores already replaced stay and the caller must not go on with mixed scores.
func (l *Leveler) rescoreGear(p *d2.Player, eq map[int]Cand, cands []Cand) error {
	if p == nil {
		return nil
	}
	w, err := gearscore.Default()
	if err != nil {
		return fmt.Errorf("leveler: gear score weights: %w", err)
	}
	h := heroOf(p)
	for slot, c := range eq {
		if c.Score == pinnedScore {
			continue
		}
		it, ok := l.gearItem(c, slot)
		if !ok {
			continue
		}
		r, err := w.Score(it, h, &it)
		if err != nil {
			return fmt.Errorf("leveler: gear score of %s: %w", p.Class, err)
		}
		c.Score = r.Score
		eq[slot] = c
	}
	for i, c := range cands {
		if len(c.Slots) == 0 {
			continue
		}
		it, ok := l.gearItem(c, c.Slots[0])
		if !ok {
			continue
		}
		var rep *gearscore.Item
		if old, ok := eq[c.Slots[0]]; ok {
			if oi, ok := l.gearItem(old, c.Slots[0]); ok {
				rep = &oi
			}
		}
		r, err := w.Score(it, h, rep)
		if err != nil {
			return fmt.Errorf("leveler: gear score of %s: %w", p.Class, err)
		}
		cands[i].Score = r.Score
	}
	return nil
}
