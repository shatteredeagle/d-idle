package merc

import "fmt"

// Gear policy: the merc score is Kolbot-SoloPlay's `mercscore` (libs/SoloPlay/Functions/DynamicTiers.js:7-114 at
// 6ce7462). The JS is not in this repo (docs/research has no copy), so every weight is tagged: V = read from the source
// in the slmercgear run (TASK-75597), U = this card could not re-read it and took the value from the SoloPlay merc table as
// remembered. Check each U row against DynamicTiers.js:8-37 before relying on it.

// mercWeights are SoloPlay's merc weights (`mercWeights`, DynamicTiers.js:8-37).
var mercWeights = struct {
	Defense, Life float64
	// Per-element resists (:31-34): fire 2, lightning 2, cold 1.5, poison 1.
	ResFire, ResLight, ResCold, ResPoison float64
	// ResMean stands in for items whose backend fills only the summed Item.Res: the mean of the four above (our shim, not in the JS).
	ResMean                                                            float64
	IAS, AttackRating, CrushingBlow, OpenWounds, LifeLeech, FHR, Regen float64
	Str, Dex, AllSkills, EleDmg                                        float64
	// Aura levels: Conviction stat 151/skill 123 x1000, Meditation 151/120 x100, Fade (Treachery) 201/2 x1000 (:41-43).
	AuraConviction, AuraMeditation, AuraFade float64
	// CTC on attack (195) and on striking (198) per percent chance (:12-20).
	AmplifyAttack, DecrepifyAttack, AmplifyStrike, DecrepifyStrike float64
}{
	// All V: DynamicTiers.js:8-37 at 6ce7462.
	Defense: 0.05, Life: 2,
	ResFire: 2, ResLight: 2, ResCold: 1.5, ResPoison: 1, ResMean: 1.625,
	IAS: 3.5, AttackRating: 0.5, CrushingBlow: 3, OpenWounds: 3, LifeLeech: 1.5, FHR: 3, Regen: 2,
	Str: 1.5, Dex: 1.5, AllSkills: 180, EleDmg: 2,
	AuraConviction: 1000, AuraMeditation: 100, AuraFade: 1000,
	AmplifyAttack: 5, DecrepifyAttack: 10, AmplifyStrike: 3, DecrepifyStrike: 8,
}

// baseScore is SoloPlay's `mercRating = 1` start (DynamicTiers.js:39, V): an item with no scored stat is worth 1.
const baseScore = 1

// runewordBaseScore is returned for an unmade runeword base (V DynamicTiers.js:105-118).
const runewordBaseScore = -1

// damageWeight is SoloPlay's MINDMG / MAXDMG / SECMINDMG / SECMAXDMG (all 3, V :11-14).
const damageWeight = 3

// dmgBlock says which damage block SoloPlay reads for a hireling class (DynamicTiers.js:66-87, V).
type dmgBlock int

const (
	dmgPrimary      dmgBlock = iota // Rogue, Iron Wolf
	dmgSecondary                    // Desert guard: the thrust block
	dmgSecondaryOrP                 // Act 5 Barbarian: secondary unless the weapon has none
)

// mercDamage is the table that makes an unknown class an error instead of a silent default.
var mercDamage = map[int]dmgBlock{
	ClassRogue:    dmgPrimary,
	ClassDesert:   dmgSecondary,
	ClassIronWolf: dmgPrimary,
	ClassBarb:     dmgSecondaryOrP,
}

// damageSum is the (min+max) the class's block contributes (V :66-87). Rogue and Iron Wolf read the primary block, Desert
// the secondary, the Act 5 Barbarian the secondary unless either secondary value is 0 (then the primary). SHIM, not in
// the JS: an empty secondary block falls back to the primary one for Desert too, so the d2dmerc reader, which fills only
// DmgMin/DmgMax today, scores as before.
func damageSum(b dmgBlock, it Item) int {
	prim := it.DmgMin + it.DmgMax
	switch b {
	case dmgPrimary:
		return prim
	case dmgSecondaryOrP:
		if it.SecDmgMin == 0 || it.SecDmgMax == 0 {
			return prim
		}
	default:
		if it.SecDmgMin+it.SecDmgMax == 0 {
			return prim
		}
	}
	return it.SecDmgMin + it.SecDmgMax
}

// resScore weighs the resists: per element when any is set, else the summed Res at the mean weight.
func resScore(it Item) float64 {
	w := &mercWeights
	if it.ResFire|it.ResLight|it.ResCold|it.ResPoison != 0 {
		return w.ResFire*float64(it.ResFire) + w.ResLight*float64(it.ResLight) +
			w.ResCold*float64(it.ResCold) + w.ResPoison*float64(it.ResPoison)
	}
	return w.ResMean * float64(it.Res)
}

// Score is the merc-specific value of an item for a hireling class: SoloPlay's mercscore, 1 + the weighted stats
// (weights above). An unknown class returns an error naming it. Difficulty does not change the score.
func Score(class int, it Item) (float64, error) {
	blk, ok := mercDamage[class]
	if !ok {
		return 0, fmt.Errorf("merc: no gear weights for hireling class %d", class)
	}
	if it.RunewordBase {
		return runewordBaseScore, nil
	}
	w := &mercWeights
	f := func(n int) float64 { return float64(n) }
	v := baseScore + w.Defense*f(it.Defense) + w.Life*f(it.Life) + resScore(it) +
		damageWeight*f(damageSum(blk, it)) +
		w.IAS*f(it.IAS) + w.AttackRating*f(it.AttackRating) + w.CrushingBlow*f(it.CrushingBlow) +
		w.OpenWounds*f(it.OpenWounds) + w.LifeLeech*f(it.LifeLeech) + w.FHR*f(it.FHR) + w.Regen*f(it.Regen) +
		w.Str*f(it.Str) + w.Dex*f(it.Dex) + w.AllSkills*f(it.AllSkills) + w.EleDmg*f(it.EleDmg) +
		w.AuraConviction*f(it.AuraConviction) + w.AuraMeditation*f(it.AuraMeditation) + w.AuraFade*f(it.AuraFade) +
		w.AmplifyAttack*f(it.AmplifyAttack) + w.DecrepifyAttack*f(it.DecrepifyAttack) +
		w.AmplifyStrike*f(it.AmplifyStrike) + w.DecrepifyStrike*f(it.DecrepifyStrike)
	return v, nil
}

// Allowed reports whether the hireling class may wear or wield it in slot (V d2decomped re/hireling.md, S for us): helm and armor are free for
// all; Rogue bow, Desert spear or polearm, Iron Wolf shield or one-handed sword, Barbarian sword (class 561).
func Allowed(class int, slot Slot, it Item) bool {
	switch slot {
	case SlotHelm:
		return it.Kind == KindHelm
	case SlotArmor:
		return it.Kind == KindArmor
	case SlotWeapon:
		switch class {
		case ClassRogue:
			return it.Kind == KindBow
		case ClassDesert:
			return it.Kind == KindSpear
		case ClassIronWolf, ClassBarb:
			return it.Kind == KindSword1H
		}
	case SlotShield:
		return class == ClassIronWolf && it.Kind == KindShield
	}
	return false
}

// ReqResult is the outcome of the requirement check, logged as `merc: reqcheck`.
type ReqResult struct {
	OK     bool
	Reason string // "ok", "level", "str", "dex", "stats unknown", "unidentified", "broken"
}

// MeetsReq checks identified, unbroken and the requirements against the MERC'S OWN level and, when strDex is on,
// his own Strength and Dexterity (d2decomped re/hireling.md: S; UNVERIFIED live, probe docs/merc.md). With strDex
// off only the level counts. A merc whose stats were not read fails closed under strDex.
func MeetsReq(it Item, m MercState, strDex bool) ReqResult {
	switch {
	case !it.Identified:
		return ReqResult{false, "unidentified"}
	case it.Broken:
		return ReqResult{false, "broken"}
	case m.Level < it.ReqLevel:
		return ReqResult{false, "level"}
	}
	if strDex {
		switch {
		case !m.StatsKnown:
			return ReqResult{false, "stats unknown"}
		case m.Str < it.ReqStr:
			return ReqResult{false, "str"}
		case m.Dex < it.ReqDex:
			return ReqResult{false, "dex"}
		}
	}
	return ReqResult{true, "ok"}
}

// EquipChoice is the verdict of EquipIfBetter.
type EquipChoice struct {
	Do      bool
	Slot    Slot
	Reason  string // "empty slot", "better by 23%", or why not ("not allowed", "level", "gain 4% < 10%", ...)
	GainPct int
	Req     ReqResult
}

// EquipIfBetter decides (d is kept for the callers' signature; the SoloPlay score ignores it) whether cand should replace the item in slot. An empty slot takes any allowed item that
// meets the requirements and scores above the SoloPlay base of 1; an occupied one needs a gain of knobs.SwapGainPct or more.
func EquipIfBetter(m MercState, slot Slot, cand Item, d Difficulty, k Knobs) EquipChoice {
	ch := EquipChoice{Slot: slot}
	if !m.Known || !m.Owned {
		ch.Reason = ReasonUnknown
		return ch
	}
	if !Allowed(m.Class, slot, cand) {
		ch.Reason = "not allowed"
		return ch
	}
	if ch.Req = MeetsReq(cand, m, k.ReqStrDex); !ch.Req.OK {
		ch.Reason = ch.Req.Reason
		return ch
	}
	cs, err := Score(m.Class, cand)
	if err != nil {
		ch.Reason = err.Error()
		return ch
	}
	cur := m.Gear[slot]
	if cur == nil {
		if cs <= baseScore {
			ch.Reason = "worthless"
			return ch
		}
		ch.Do, ch.Reason = true, "empty slot"
		return ch
	}
	os, err := Score(m.Class, *cur)
	if err != nil {
		ch.Reason = err.Error()
		return ch
	}
	if os <= baseScore {
		ch.Do, ch.Reason, ch.GainPct = cs > baseScore, "replaces worthless", 100
		return ch
	}
	ch.GainPct = int((cs - os) * 100 / os)
	if ch.GainPct >= k.SwapGainPct && cs > os {
		ch.Do, ch.Reason = true, fmt.Sprintf("better by %d%%", ch.GainPct)
		return ch
	}
	ch.Reason = fmt.Sprintf("gain %d%% < %d%%", ch.GainPct, k.SwapGainPct)
	return ch
}

// StripStep is one item to take off.
type StripStep struct {
	Slot Slot
	Item Item
}

// StripPlan is what to do before a replacing hire destroys the merc's gear.
type StripPlan struct {
	Steps []StripStep
	// CellsNeeded is the pack space the taken-off items occupy (about 18 for helm 2x2, armor 2x3, polearm 2x4).
	CellsNeeded int
	// StashCells is how much of that must be stashed first because FreeCells is short (0 = none, -1 when FreeCells unknown: stash everything it needs).
	StashCells int
}

// PlanStrip lists the worn items, weapon first, and the space they need. freeCells < 0 means unknown, in which case
// the whole footprint is requested as stash space (the safe reading).
func PlanStrip(m MercState, freeCells int) StripPlan {
	var p StripPlan
	for _, s := range []Slot{SlotWeapon, SlotShield, SlotArmor, SlotHelm} {
		if it := m.Gear[s]; it != nil {
			p.Steps = append(p.Steps, StripStep{s, *it})
			p.CellsNeeded += it.Cells()
		}
	}
	switch {
	case p.CellsNeeded == 0:
	case freeCells < 0:
		p.StashCells = p.CellsNeeded
	case freeCells < p.CellsNeeded:
		p.StashCells = p.CellsNeeded - freeCells
	}
	return p
}

// PotionCtx is the fight situation for a merc potion.
type PotionCtx struct {
	FightTrivial   bool
	HealingPotions int // in the belt
}

// ShouldGiveHealing: only healing, only below knobs.PotionLifePct, only in a non-trivial fight, only from potions the
// player carries anyway. Rejuvenation is NOT given: d2decomped lists only healing, antidote and thawing for the
// merc (conflict with docs/sme/mercenary.md, UNVERIFIED, probe docs/merc.md).
func ShouldGiveHealing(m MercState, c PotionCtx, k Knobs) bool {
	return m.Known && m.Owned && m.Alive && m.LifePct > 0 && m.LifePct < k.PotionLifePct && !c.FightTrivial && c.HealingPotions > 0
}

// BuyPotionsForMerc is always false: the merc never gets potions bought for him (plan-v2 section 3).
func BuyPotionsForMerc() bool { return false }
