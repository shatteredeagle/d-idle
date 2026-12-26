package gear

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed onehand2h.json
var oneHand2hJSON []byte

// oneHand2hClass reports whether the class (three-letter code) may wear a 1or2handed base as a one-hander in a pair.
// A class with no row is an error that names it: no silent default.
func oneHand2hClass(cc string) (bool, error) {
	var f struct {
		Classes map[string]bool `json:"classes"`
	}
	if err := json.Unmarshal(oneHand2hJSON, &f); err != nil {
		return false, fmt.Errorf("gear: onehand2h.json: %w", err)
	}
	v, ok := f.Classes[cc]
	if !ok {
		return false, fmt.Errorf("gear: onehand2h.json has no row for class %q", cc)
	}
	return v, nil
}

// OneHandAvgDamage is the average of the one-hand damage columns (mindam/maxdam, not 2handmindam/2handmaxdam) of a base.
// U: whether game.exe swings a 1or2handed base with these columns when it is worn in one hand next to another weapon
// (decomp q4 answer 5, not traced). A scorer that ranks pair candidates should use it for a base that SecondWeaponFor
// may offer as a one-hander, not the two-hand columns.
func OneHandAvgDamage(code string) float64 {
	b := load().Bases[code]
	return float64(b.MinDam+b.MaxDam) / 2
}

// SecondWeaponFor is SecondWeapon with the knob items.oneHand2h. Off it is SecondWeapon exactly. On, a 1or2handed base
// counts as a one-hander (main hand and candidate) when the class of the build's main attack skill allows it
// (onehand2h.json); a true two-hander never does. The error names a class that has no row in the data.
func SecondWeaponFor(build string, clvl int, e Equipped, pack []string, oneHand2h bool) (string, error) {
	if !oneHand2h || !NeedsPair(build, clvl) {
		return SecondWeapon(build, clvl, e, pack), nil
	}
	m, err := MainAttackAt(build, clvl)
	if err != nil {
		return "", err
	}
	sk, _ := skillReq(m.Skill)
	allowed, err := oneHand2hClass(sk.Class)
	if err != nil {
		return "", err
	}
	oneHanded := func(code string) bool {
		b := load().Bases[code]
		return !b.TwoHanded || (allowed && b.OneOrTwo)
	}
	if e.Weapon == "" || !oneHanded(e.Weapon) {
		return "", nil
	}
	if ok, _ := SkillHandsOK(m.Skill, e); ok {
		return "", nil
	}
	for _, c := range pack {
		if b, ok := load().Bases[c]; !ok || !oneHanded(c) || b.Stackable {
			continue
		}
		if ok, _ := SkillHandsOK(m.Skill, Equipped{Weapon: e.Weapon, Offhand: c}); ok {
			return c, nil
		}
	}
	return "", nil
}
