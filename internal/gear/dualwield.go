package gear

import (
	_ "embed"
	"encoding/json"
	"slices"

	"d2lod-bot/internal/plandata"
)

//go:embed dualwield.json
var dualWieldJSON []byte

// dualWieldSkill is the pair-needing skill a class holds two weapons for when its build table has no main_attack rows
// (the SoloLeveling Barbarian tables: their plan rows are skills and stats only). "" when the class has no row.
// The data lives here and not in combat/classdata/profiles.json because combat imports this package.
func dualWieldSkill(class string) string {
	var f struct {
		Classes map[string]string `json:"classes"`
	}
	if json.Unmarshal(dualWieldJSON, &f) != nil {
		return ""
	}
	return f.Classes[ClassCode(class)]
}

// pairSkill is the skill that needs a weapon in both hands for the build at clvl, "" when none. A build with main_attack
// rows answers from them (unchanged). Any other plan table answers from its class row in dualwield.json, from the clvl
// the skill is learnable (skills.txt reqlevel): the SoloLeveling equip loop wears a second qualifying one-hand weapon in
// the off-hand instead of the shield (Functions/ItemOverrides.js, docs/barbdual.md).
func pairSkill(build string, clvl int) string {
	if slices.Contains(buildNames, build) {
		m, err := MainAttackAt(build, clvl)
		if err != nil {
			return ""
		}
		if r, ok := skillReq(m.Skill); ok && len(r.ItypeB) > 0 {
			return m.Skill
		}
		return ""
	}
	b, err := plandata.FS.ReadFile("build-" + build + ".json")
	if err != nil {
		return ""
	}
	var f struct {
		Class string `json:"class"`
	}
	if json.Unmarshal(b, &f) != nil {
		return ""
	}
	sk := dualWieldSkill(f.Class)
	// No class row, or no game tables (the merge gate has none): no pair, never a panic from load().
	if sk == "" || Available() != nil {
		return ""
	}
	if r, ok := skillReq(sk); !ok || len(r.ItypeB) == 0 || clvl < r.ReqLevel {
		return ""
	}
	return sk
}
