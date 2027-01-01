package d2

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// ClassTraits are the per-class facts several packages used to write out as a class list (build flexibility audit rows 27
// to 29). Caster: every attack costs mana and life is thin (gear gate, den floor, merc auras). ManaNeed ranks the mana
// dependence: 0 none, 1 occasional, 2 every attack (docs/classes/*.md section 7, S). The numbers live in classtraits.json.
type ClassTraits struct {
	// BaseStr: the class's level 1 Strength (V: charstats.txt). StarterArmorStr (default row only): the Strength of the
	// cheapest body armor, Quilted Armor (V: armor.txt). See StrFloorFor.
	BaseStr         int  `json:"baseStr"`
	StarterArmorStr int  `json:"starterArmorStr"`
	Caster          bool `json:"caster"`
	// NoCurse: the merc score ignores a weapon's Amplify/Decrepify curse-on-hit chances for this class (SoloPlay scores them
	// only for classes that are not Sorceress, Necromancer or Assassin; V DynamicTiers.js:89 @6ce7462). Not Caster: Druid is
	// a caster there but scores curses, Assassin is no caster but does not.
	NoCurse  bool `json:"noCurse"`
	ManaNeed int  `json:"manaNeed"`
	// ManaFromClvl: below this character level the class behaves as ManaNeed 0 (no mana column, shrine, drinking or
	// Mana Burn rule); 0 = no gate. Barbarian 6: SoloLeveling starts its mana belt column at clvl 6 (Barbarian.Start.js:108).
	ManaFromClvl int `json:"manaFromClvl"`
	// ManaKitBarPct: the road guard asks a caster for mana potions worth at least this
	// percent of its max mana (rounded up, at least one, never above the flat count). 0 = the flat count (U: judgment; a
	// 65 mana Sorceress with 30 mana potions is asked 1, one with 100 mana is asked 2 as before).
	ManaKitBarPct int `json:"manaKitBarPct"`
	// MercEarlyRogue: the class takes the Act 1 Rogue (cold arrow, slows) before Blood Raven is done, because its own damage
	// comes late (summoners; Necromancer SME delta, docs/probes/necro-readiness-2026-11-26.md, S). Default false.
	MercEarlyRogue bool `json:"mercEarlyRogue"`
	// MercAura: the Act 2 hireling aura the class wants, by difficulty ("normal", "nightmare", "hell") to a skills.txt aura
	// name. An absent difficulty means "no class preference" (the caller's default). Design: docs/design/merc-aura-by-archetype.md.
	MercAura map[string]string `json:"mercAura"`
	// PackBuffer: spare potions carried in the pack on top of the kit minimum, by character level (rows ascending by
	// FromClvl; the last row not above the level applies; no row = no buffer). See PackBufferFor.
	PackBuffer []PackBufferRow `json:"packBuffer"`
}

// PackBufferRow is one level band of a class's pack buffer. HP is a count; mana scales to the hero's pool: MPBarPct is the
// percent of max mana the spare mana potions restore together (rounded up to whole potions, at least MPMin, at most MPMax).
// MPBarPct 0 = no spare mana. The numbers are judgment (U), ideas only from the SoloLeveling read (docs/research/pack-buffer-2026-12-05.md).
type PackBufferRow struct {
	FromClvl int `json:"fromClvl"`
	HP       int `json:"hp"`
	MPBarPct int `json:"mpBarPct"`
	MPMin    int `json:"mpMin"`
	MPMax    int `json:"mpMax"`
}

// MercAuraFor returns the class's wanted merc aura for a difficulty ("normal", "nightmare", "hell", case-insensitive).
// ok is false when the class has no preference; an unknown class is an error naming it.
func MercAuraFor(c Class, diff string) (aura string, ok bool, err error) {
	t, err := TraitsOf(c)
	if err != nil {
		return "", false, err
	}
	aura, ok = t.MercAura[strings.ToLower(diff)]
	return aura, ok, nil
}

// DefaultMercAura is the "default" row of classtraits.json: the hireling skill a class without its own mercAura row
// wants. key is a difficulty ("normal", "nightmare", "hell": the Act 2 aura) or "rogue" (the Act 1 Rogue's arrow
// skill). The values are the former Go literals of town.HirePolicy, task/act2.go and cmd/d2bot/mercwire.go (S).
func DefaultMercAura(key string) (string, error) {
	a, ok := classTraits[defaultTraitsRow].MercAura[strings.ToLower(key)]
	if !ok {
		return "", fmt.Errorf("d2: classtraits.json default row has no mercAura %q", key)
	}
	return a, nil
}

const defaultTraitsRow = "default"

//go:embed classtraits.json
var classTraitsJSON []byte

var classTraits = func() map[string]ClassTraits {
	m := map[string]ClassTraits{}
	if err := json.Unmarshal(classTraitsJSON, &m); err != nil {
		panic("d2: classtraits.json: " + err.Error())
	}
	for _, n := range classNames {
		if _, ok := m[n]; !ok {
			panic("d2: classtraits.json has no row for " + n)
		}
		for d, a := range m[n].MercAura {
			if (d != "normal" && d != "nightmare" && d != "hell") || a == "" {
				panic("d2: classtraits.json: bad mercAura entry for " + n + ": " + d)
			}
		}
	}
	for _, n := range classNames {
		prev := 0
		for _, r := range m[n].PackBuffer {
			if r.FromClvl <= prev || r.HP < 0 || r.MPBarPct < 0 || r.MPMin < 0 || r.MPMax < r.MPMin {
				panic("d2: classtraits.json: bad packBuffer row for " + n)
			}
			prev = r.FromClvl
		}
	}
	for _, n := range classNames {
		if m[n].BaseStr <= 0 {
			panic("d2: classtraits.json: no baseStr for " + n)
		}
	}
	if m[defaultTraitsRow].StarterArmorStr <= 0 {
		panic("d2: classtraits.json: the default row has no starterArmorStr")
	}
	for _, k := range []string{"normal", "nightmare", "hell", "rogue"} {
		if m[defaultTraitsRow].MercAura[k] == "" {
			panic("d2: classtraits.json: the default row has no mercAura " + k)
		}
	}
	return m
}()

// TraitsOf returns the row of a class; an unknown class is an error naming it, never another class's row.
func TraitsOf(c Class) (ClassTraits, error) {
	t, ok := classTraits[c.String()]
	if !ok {
		return ClassTraits{}, fmt.Errorf("d2: no class traits for %s", c)
	}
	return t, nil
}

// TraitsByName is TraitsOf for the class name strings some packages carry ("Sorceress").
func TraitsByName(name string) (ClassTraits, error) {
	t, ok := classTraits[name]
	if !ok {
		return ClassTraits{}, fmt.Errorf("d2: no class traits for %q", name)
	}
	return t, nil
}

// StrFloorFor is the base Strength a class needs before it can wear the cheapest body armor: Quilted Armor's requirement
// when the class starts below it (Sorceress, Str 10), else 0 (no floor). An unknown class is an error naming it.
func StrFloorFor(c Class) (int, error) {
	t, err := TraitsOf(c)
	if err != nil {
		return 0, err
	}
	if need := classTraits[defaultTraitsRow].StarterArmorStr; t.BaseStr < need {
		return need, nil
	}
	return 0, nil
}

// Caster reports the caster trait; false for an unknown class (a corrupt class byte is not a caster, and TraitsOf names it).
func (c Class) Caster() bool { t, _ := TraitsOf(c); return t.Caster }

// NoCurseFor reports the noCurse trait of a class; an unknown class is an error naming it, never a guess.
func NoCurseFor(c Class) (bool, error) {
	t, err := TraitsOf(c)
	return t.NoCurse, err
}

// ManaNeed is the mana dependence rank; an unknown class reads 1 (occasional), the old default for classes without a row.
func (c Class) ManaNeed() int {
	if t, err := TraitsOf(c); err == nil {
		return t.ManaNeed
	}
	return 1
}

// ManaNeedAt is ManaNeed at a character level: 0 below the class's ManaFromClvl, the class value from it. An unknown
// class is an error naming it.
func ManaNeedAt(c Class, clvl int) (int, error) {
	t, err := TraitsOf(c)
	if err != nil {
		return 0, err
	}
	if clvl < t.ManaFromClvl {
		return 0, nil
	}
	return t.ManaNeed, nil
}

// ManaNeedAt is the method form of the package function; an unknown class reads 1 like ManaNeed.
func (c Class) ManaNeedAt(clvl int) int {
	if n, err := ManaNeedAt(c, clvl); err == nil {
		return n
	}
	return 1
}

// PackBufferFor is the spare potions a hero of class c at character level clvl carries in the pack beyond the kit minimum:
// healing as a count, mana scaled to maxMana with potions of manaRestore each (the early shop's Minor Mana Potion). A level
// below the class's first row, or a class with no rows, gets none; an unknown class is an error naming it. Unknown max mana
// (0) with a mana row asks the row's minimum.
func PackBufferFor(c Class, clvl, maxMana, manaRestore int) (hp, mp int, err error) {
	t, err := TraitsOf(c)
	if err != nil {
		return 0, 0, err
	}
	hp, mp = packBufferOf(t.PackBuffer, clvl, maxMana, manaRestore)
	return hp, mp, nil
}

// packBufferOf is PackBufferFor over a row list (the class table, or a synthetic one in a test).
func packBufferOf(rows []PackBufferRow, clvl, maxMana, manaRestore int) (hp, mp int) {
	var row *PackBufferRow
	for i := range rows {
		if rows[i].FromClvl <= clvl {
			row = &rows[i]
		}
	}
	if row == nil {
		return 0, 0
	}
	hp = row.HP
	if row.MPBarPct > 0 {
		mp = row.MPMin
		if maxMana > 0 && manaRestore > 0 {
			mp = (maxMana*row.MPBarPct + 100*manaRestore - 1) / (100 * manaRestore)
		}
		mp = min(max(mp, row.MPMin), row.MPMax)
	}
	return hp, mp
}
