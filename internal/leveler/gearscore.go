package leveler

import (
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gearscore"
)

// Gear score equip (card slgear, knob leveler.gearScore, default 1 since card gsdefault). With the knob on, gearState and the shop's stock
// are rated by internal/gearscore instead of scoreOf: ChooseGearFor, its margin and every other rule stay as they are,
// only the number changes. Weights are data (internal/gearscore/weights.json). Items the score cannot read (stat list
// not identified) are rated from their base alone: defense of armor, damage of weapons, belt columns. U: the margin
// constants were tuned for scoreOf; they are kept unchanged for this experiment.

// Stat ids of the SoloLeveling terms. V: ids and names checked against the game's itemstatcost table by
// TestGearStatIDsMatchTable (runs where the tables are installed); the skill sub-index encodings are noted at use.
const (
	stToHit       = 19  // tohit (attack rating)
	stToBlock     = 20  // toblock
	stMinDmg      = 21  // mindamage
	stMaxDmg      = 22  // maxdamage
	stManaRecov   = 26  // manarecovery (the item stat is 27; both are summed)
	stManaRecovB  = 27  // manarecoverybonus
	stDmgRedFlat  = 34  // normal_damage_reduction
	stMagRedFlat  = 35  // magic_damage_reduction
	stDmgResPct   = 36  // damageresist
	stMagResPct   = 37  // magicresist
	stPoisMin     = 57  // poisonmindam, weighed 125/256 like SoloLeveling
	stLifeLeech   = 60  // lifedrainmindam
	stManaLeech   = 62  // manadrainmindam
	stHPRegen     = 74  // hpregen
	stIAS         = 93  // item_fasterattackrate
	stFHR         = 99  // item_fastergethitrate
	stFBR         = 102 // item_fasterblockrate (counted with block, as SoloLeveling does)
	stSingleSkill = 107 // item_singleskill, sub index = skill id
	stDemonDmg    = 121 // item_demondamage_percent
	stUndeadDmg   = 122 // item_undeaddamage_percent
	stOpenWounds  = 135 // item_openwounds
	stCrushing    = 136 // item_crushingblow
	stDeadly      = 141 // item_deadlystrike
	stCBF         = 153 // item_cannotbefrozen
	stHPPerLevel  = 216 // item_hp_perlevel (SoloLeveling DT:302, divided by 2048 and multiplied by the character level)
	stMPPerLevel  = 217 // item_mana_perlevel (DT:303)
	// item_manaafterkill, read by the derived mana path only (gearscore.StatManaAfterKill). The id is asserted against
	// the itemstatcost table by TestGearStatIDsMatchTable (V where the tables are installed, U on a box without them).
	stManaAfterKill = gearscore.StatManaAfterKill
)

// Elemental damage min/max ids: fire 48-49, light 50-51, magic 52-53, cold 54-55 (SoloLeveling sums all eight).
var eleDmgStats = [8]int{48, 49, 50, 51, 52, 53, 54, 55}

// Absorb percent stats of fire, light, magic and cold. The flat absorb stats (143..149 odd) are not summed:
// SoloLeveling weighs only the percent ones (DT:326) and the flat values are on another scale.
var absorbPctStats = [4]int{142, 144, 146, 148}

func (l *Leveler) gearScoreOn() bool {
	return l.e != nil && l.e.Tune != nil && l.e.Tune.Leveler.GearScore > 0
}

// gearScoreDerived is leveler.gearScore 2: the derived score decides, the weights score is logged beside it (gearwire.go).
func (l *Leveler) gearScoreDerived() bool {
	return l.e != nil && l.e.Tune != nil && l.e.Tune.Leveler.GearScore >= 2
}

var bodyGearSlot = map[int]string{
	d2.BodyHead: "head", d2.BodyNeck: "amulet", d2.BodyTorso: "body", d2.BodyRHand: "weapon", d2.BodyLHand: "shield",
	d2.BodyRRing: "ring", d2.BodyLRing: "ring", d2.BodyBelt: "belt", d2.BodyFeet: "boots", d2.BodyGloves: "gloves",
}

// heroBuild is what the scorer needs of the hero's build: the plan build id (empty: the class default row) and the
// skills the active table buys points in, which stand in for SoloLeveling's wanted and useful skills (data: the table).
type heroBuild struct {
	id    string       // gearscore build id, "" when the active table is not one the weights know
	class int          // class id, the sub index of the class skill stat
	tab   int          // skill tab (0..2) holding most of the table's points, -1 when unknown
	keys  map[int]bool // skill ids the table buys
	level int          // character level, for the per-level life and mana stats
}

// buildInfo reads the active build table of p. Any failure (no table, no skill data) leaves the class default without
// key or tab skills (the class default row). The table's Name is the gearscore build id; a table the weights do not
// list is an error naming it (build flexibility: never score as another build).
func (l *Leveler) buildInfo(p *d2.Player, w *gearscore.Weights) (heroBuild, error) {
	gb := heroBuild{class: int(p.Class), tab: -1, level: p.Level}
	if l.builds == nil { // a Leveler not made by New has no tables
		return gb, nil
	}
	b, err := l.buildFor(p)
	if err != nil || b == nil {
		return gb, nil
	}
	if _, ok := w.Builds[b.Name]; !ok {
		return gb, fmt.Errorf("leveler: gear score: build table %q has no row in the gear weights", b.Name)
	}
	gb.id = b.Name
	if l.e.Data == nil {
		return gb, nil
	}
	var pages [4]int
	gb.keys = map[int]bool{}
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			if sk := l.e.Data.SkillByName(sp.Skill); sk != nil {
				gb.keys[sk.ID] = true
				if sk.Page >= 1 && sk.Page <= 3 {
					pages[sk.Page] += sp.Points
				}
			}
		}
	}
	best := 0
	for pg := 1; pg <= 3; pg++ {
		if pages[pg] > best {
			best, gb.tab = pages[pg], pg-1
		}
	}
	return gb, nil
}

// fillStats sets the SoloLeveling terms from an identified item's stat list.
func fillStats(it *gearscore.Item, st d2.Stats, gb heroBuild) {
	g := func(id int) int { return int(st.Get(id)) }
	it.AddStr, it.AddDex, it.MagicFind = g(d2.StatStrength), g(d2.StatDexterity), g(d2.StatMagicFind)
	it.FHR, it.FRW = g(stFHR), g(stFRW)
	it.Block = g(stToBlock) + g(stFBR)
	it.CannotBeFrozen = g(stCBF) > 0
	it.FCR, it.IAS = g(stFCR), g(stIAS)
	it.HPRegen, it.ManaRegen = g(stHPRegen), g(stManaRecovB)+g(stManaRecov)
	it.MinDmg, it.MaxDmg = g(stMinDmg), g(stMaxDmg)
	for _, id := range eleDmgStats {
		it.EleDmg += float64(g(id))
	}
	it.EleDmg += float64(g(stPoisMin)) * 125 / 256
	it.AttackRating = g(stToHit)
	it.CrushingBlow, it.OpenWounds, it.DeadlyStrike = g(stCrushing), g(stOpenWounds), g(stDeadly)
	it.DmgToUndead, it.DmgToDemons = g(stUndeadDmg), g(stDemonDmg)
	it.LifeLeech, it.ManaLeech = g(stLifeLeech), g(stManaLeech)
	for _, id := range absorbPctStats {
		it.Absorb += g(id)
	}
	it.DmgReduction, it.DmgResistPct = g(stDmgRedFlat), g(stDmgResPct)
	it.MagicReduction, it.MagicResistPct = g(stMagRedFlat), g(stMagResPct)
	it.ManaAfterKill = g(stManaAfterKill)
	it.AllSkills = g(stAllSkills)
	// Class skills: sub index = class id (statdesc descfunc 13). Tab skills: sub index = tab + 8 * class (statdesc
	// descfunc 14, U). Only the hero's own class and build tab count.
	it.ClassSkills = int(st[uint32(gb.class)<<16|stClassSkills])
	if gb.tab >= 0 {
		it.TabSkills = int(st[uint32(gb.class*8+gb.tab)<<16|stTabSkills])
	}
	for sub := range gb.keys {
		it.KeySkills += int(st[uint32(sub)<<16|stSingleSkill])
	}
}

// gearItem converts a candidate to the scorer's item for body location slot; ok is false for what it cannot rate.
func (l *Leveler) gearItem(c Cand, slot int, gb heroBuild) (gearscore.Item, bool) {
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
		// SoloLeveling DT:302-303: HP = vitality + maxhp + hp_perlevel / 2048 * level, mana likewise with energy. U: the
		// per-level stat is stored times 256 like maxhp, so the 2048 divisor is taken as SoloLeveling has it.
		it.Life = int(c.st.Get(d2.StatVitality)) + int(c.st.Get(stMaxLife))/256 + int(c.st.Get(stHPPerLevel))*gb.level/2048
		it.Mana = int(c.st.Get(d2.StatEnergy)) + int(c.st.Get(stMaxMana))/256 + int(c.st.Get(stMPPerLevel))*gb.level/2048
		it.Resist = [4]int{int(c.st.Get(stFireRes)), int(c.st.Get(stColdRes)), int(c.st.Get(stLightRes)), int(c.st.Get(stPoisRes))}
		fillStats(&it, c.st, gb)
	}
	return it, true
}

func heroOf(p *d2.Player, build string) gearscore.Hero {
	mr := min(p.MaxResist.Fire, p.MaxResist.Cold, p.MaxResist.Lightning, p.MaxResist.Poison)
	return gearscore.Hero{Class: p.Class.String(), Level: p.Level, Str: p.Strength, Dex: p.Dexterity, Difficulty: int(p.Difficulty),
		Resist: [4]int{p.Resist.Fire, p.Resist.Cold, p.Resist.Lightning, p.Resist.Poison}, MaxResBonus: mr, Build: build}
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
	gb, err := l.buildInfo(p, w)
	if err != nil {
		return err
	}
	h := heroOf(p, gb.id)
	for _, c := range eq { // the worn gear already gives cannot-be-frozen
		if c.st != nil && c.st.Get(stCBF) > 0 && c.Unit.Item != nil && c.Unit.Item.Identified() {
			h.CannotBeFrozen = true
		}
	}
	var dv *derivedScorer
	if l.gearScoreDerived() {
		if dv, err = l.newDerivedScorer(p, w, gb, eq, nil); err != nil {
			return fmt.Errorf("leveler: gear score of %s: %w", p.Class, err)
		}
	}
	// rate is the score of it replacing rep in slot: the weights score, or at gearScore 2 the derived score, with one
	// log line carrying both (gsarm reads it).
	rate := func(role string, c Cand, slot int, it gearscore.Item, rep *gearscore.Item) (float64, error) {
		r, err := w.Score(it, h, rep)
		if err != nil {
			return 0, fmt.Errorf("leveler: gear score of %s: %w", p.Class, err)
		}
		if dv == nil {
			return r.Score, nil
		}
		d, err := dv.score(slot, it, h, rep)
		if err != nil {
			return 0, fmt.Errorf("leveler: derived gear score of %s: %w", p.Class, err)
		}
		l.logf("gearscore", "role", role, "slot", it.Slot, "item", c.Name, "id", c.Unit.ID, "weights", r.Score, "derived", d.Score)
		return d.Score, nil
	}
	for slot, c := range eq {
		if c.Score == pinnedScore {
			continue
		}
		it, ok := l.gearItem(c, slot, gb)
		if !ok {
			continue
		}
		sc, err := rate("worn", c, slot, it, &it)
		if err != nil {
			return err
		}
		c.Score = sc + c.Lift // the gear score replaces the launcher lift: put it back
		eq[slot] = c
	}
	for i, c := range cands {
		if len(c.Slots) == 0 {
			continue
		}
		it, ok := l.gearItem(c, c.Slots[0], gb)
		if !ok {
			continue
		}
		var rep *gearscore.Item
		if old, ok := eq[c.Slots[0]]; ok {
			if oi, ok := l.gearItem(old, c.Slots[0], gb); ok {
				rep = &oi
			}
		}
		sc, err := rate("candidate", c, c.Slots[0], it, rep)
		if err != nil {
			return err
		}
		cands[i].Score = sc + c.Lift
	}
	return nil
}
