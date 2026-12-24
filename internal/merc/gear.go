package merc

import "fmt"

// Gear policy: the merc score is Kolbot-SoloPlay's `mercscore` (libs/SoloPlay/Functions/DynamicTiers.js:7-114 at
// 6ce7462, V read in this run), restricted to the stats merc.Item carries today.

// mercWeights are SoloPlay's merc weights (`mercWeights`, DynamicTiers.js:8-37, V). Only the keys merc.Item can fill
// are used; the rest (IAS, AR, CB, OW, LL, FHR, regen, Str, Dex, all skills, per-element resists, elemental damage,
// auras, CTC curses) need Item fields that live in types.go, outside this card (U: not scored yet).
var mercWeights = struct {
	Defense, Life, Res float64
}{
	Defense: 0.05, // DEF
	Life:    2,    // HP
	// Item.Res is the SUM of the four resists, SoloPlay weighs fire 2, lightning 2, cold 1.5, poison 1 (V :31-34).
	// The mean of those, 1.625, stands in until Item carries them apart (U approximation).
	Res: 1.625,
}

// baseScore is SoloPlay's `mercRating = 1` start (DynamicTiers.js:39, V): an item with no scored stat is worth 1.
const baseScore = 1

// damageWeight is SoloPlay's MINDMG / MAXDMG / SECMINDMG / SECMAXDMG (all 3, V :11-14).
const damageWeight = 3

// mercDamage says which damage block SoloPlay reads for a hireling class (DynamicTiers.js:66-87, V): the primary
// min/max for the Rogue and Iron Wolf, the secondary (thrust) one for the Desert guard and, unless the weapon has
// none, the Act 5 Barbarian. Item has a single DmgMin/DmgMax pair, which the backend fills with the block
// the merc uses (U: the reader does that), so every known class weighs it the same; the table is what makes an unknown
// class an error instead of a silent default.
var mercDamage = map[int]float64{
	ClassRogue:    damageWeight,
	ClassDesert:   damageWeight,
	ClassIronWolf: damageWeight,
	ClassBarb:     damageWeight,
}

// Score is the merc-specific value of an item for a hireling class: SoloPlay's mercscore on the stats Item has,
// 1 + defense*0.05 + life*2 + resists*1.625 + (min+max damage)*3. An unknown class returns an error naming it.
// Difficulty no longer changes the score (SoloPlay has no such rule; the old Hell-only resists were a U judgment).
func Score(class int, it Item) (float64, error) {
	dw, ok := mercDamage[class]
	if !ok {
		return 0, fmt.Errorf("merc: no gear weights for hireling class %d", class)
	}
	v := baseScore + mercWeights.Defense*float64(it.Defense) + mercWeights.Life*float64(it.Life) +
		mercWeights.Res*float64(it.Res) + dw*float64(it.DmgMin+it.DmgMax)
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
