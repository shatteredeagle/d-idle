package loot

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Item stat ids (stat list, sub 0). U: ids from the public stat table; armorclass includes the base defense for armor
// whose stat list has it, otherwise the base is read from armor.txt.
const (
	statArmorClass = 31
	statAllSkills  = 127
	statPoisonRes  = 45
)

// WearScore ranks two wearable items for the same slot in the early game (docs/sme/early-gear-policy.md): defense plus
// 10 per +all skills plus the point sum of resists plus max life. The weights are a judgement (U): at clvl 1-15 the
// only question is "is it better than what I wear", and an item with +skills or resists or life is, defense aside.
func WearScore(b *data.ItemBase, st d2.Stats) int {
	if b == nil {
		return 0
	}
	def := (b.MinAC + b.MaxAC) / 2
	if st.Has(statArmorClass) {
		def = max(def, int(st.Get(statArmorClass)))
	}
	res := 0
	for _, id := range []int{d2.StatFireRes, d2.StatColdRes, d2.StatLightRes, statPoisonRes} {
		res += int(st.Get(id))
	}
	return def + 10*int(st.Get(statAllSkills)) + res + st.Fixed(d2.StatMaxLife)
}

// wearSlots maps the body locations of the early-gear slots to the itemtypes bodyloc code.
var wearSlots = []struct {
	loc  string
	body int
}{
	{"tors", d2.BodyTorso}, {"head", d2.BodyHead}, {"feet", d2.BodyFeet}, {"glov", d2.BodyGloves},
	{"belt", d2.BodyBelt}, {"larm", d2.BodyLHand},
}

// WearSlot is the armor body slot base b fills (a shield for larm), ok false for anything else.
func WearSlot(db *data.DB, b *data.ItemBase) (body int, ok bool) {
	if b == nil || db == nil || b.Kind != data.KindArmor {
		return 0, false
	}
	ty := db.ItemType(b.Type)
	if ty == nil {
		return 0, false
	}
	for _, w := range wearSlots {
		if ty.BodyLocs[0] == w.loc || ty.BodyLocs[1] == w.loc {
			return w.body, true
		}
	}
	return 0, false
}

// MinLauncherGain is the average base damage a bow or crossbow must add over the worn one to be worth a swap (Short Bow
// 2 to Hunter's Bow 5; the ladder rises by 2 to 8 per step). Town and the pickit share it.
const MinLauncherGain = 2

// MinMeleeGain is the average base damage a one-hand melee weapon must add over the worn one to be kept or bought
// (Hand Axe 4 to Scepter 8; the ladder rises by 2 to 6 per step). Town and the pickit share it.
const MinMeleeGain = 2

// MeleeOneHand reports whether b is a one-hand melee weapon base: no launcher, no thrown or missile weapon, no two-hander.
func MeleeOneHand(db *data.DB, b *data.ItemBase) bool {
	return b != nil && b.Kind == data.KindWeapon && !b.TwoHanded && LauncherFamily(db, b) == "" &&
		!db.IsA(b.Type, "miss") && !db.IsA(b.Type, "thro")
}

// LauncherFamily names the ammo family of a bow or crossbow base ("bow" shoots arrows, "xbow" bolts), "" for anything else.
func LauncherFamily(db *data.DB, b *data.ItemBase) string {
	for _, f := range []string{"bow", "xbow"} {
		if b != nil && db.IsA(b.Type, f) {
			return f
		}
	}
	return ""
}

// BaseDamage is the average damage of a weapon base (the two-handed row for a two-hander), 0 for anything else.
func BaseDamage(b *data.ItemBase) int {
	if b == nil || b.Kind != data.KindWeapon {
		return 0
	}
	if b.TwoHanded {
		return (b.TwoMinDam + b.TwoMaxDam) / 2
	}
	return (b.MinDam + b.MaxDam) / 2
}
