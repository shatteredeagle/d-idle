package combat

import "fmt"

// BuffLevelRow gates one member of a Profile.Buffs group (card buffbylevel, TASK-2121 AC2). With knob
// combat.buffByLevel 1 the member is skipped while its effective skill level is under MinLevel and the group moves on
// to its next member; a member without a row, or any member with the knob 0, is walked in list order as before.
type BuffLevelRow struct {
	Skill    string `json:"skill"`
	MinLevel int    `json:"minLevel"`
	Source   string `json:"source"` // V, S or U first
}

// buffLevelOK reports whether a buff group member passes its level row at the given effective skill level.
func (p *Profile) buffLevelOK(name string, level int) bool {
	if p == nil {
		return true
	}
	for _, r := range p.BuffLevels {
		if r.Skill == name && level < r.MinLevel {
			return false
		}
	}
	return true
}

// validateBuffLevels names the profile and the row of the first bad row: a skill that is in no buff group, a minLevel
// under 1, a missing source or a skill twice.
func validateBuffLevels(ps []Profile) error {
	for i := range ps {
		p := &ps[i]
		seen := map[string]bool{}
		for _, r := range p.BuffLevels {
			in := false
			for _, g := range p.Buffs {
				for _, n := range g {
					in = in || n == r.Skill
				}
			}
			var err error
			switch {
			case !in:
				err = fmt.Errorf("skill %q is in no buff group", r.Skill)
			case seen[r.Skill]:
				err = fmt.Errorf("skill %q twice", r.Skill)
			case r.MinLevel < 1:
				err = fmt.Errorf("skill %q minLevel %d under 1", r.Skill, r.MinLevel)
			case r.Source == "":
				err = fmt.Errorf("skill %q has no source tag", r.Skill)
			}
			if err != nil {
				return fmt.Errorf("combat: profile %s/%s buffLevels: %w", p.Class, p.Build, err)
			}
			seen[r.Skill] = true
		}
	}
	return nil
}
