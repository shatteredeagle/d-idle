package combat

import (
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
)

// Skill rows (card palskills, ideas from the Kolbot Paladin attack file, Precast.js and SoloLeveling; rules and numbers
// ours, U). One row per skill name holds the per-skill conditions that used to be code or missing: a target filter
// (Holy Bolt hurts the undead only), a no-walk flag (Smite is cast from where the hero stands), a hold-off distance from
// exploding monsters (dolls; the explosion hurts the caster in reach), a worn-item precondition (Holy Shield needs a
// shield) and a recast margin for a timed buff. Go names no skill and no class: the profile lists the rows, a profile
// without a row plays as before, a row for a skill the hero does not know is inert.

// SkillRow is one row of Profile.SkillRows.
type SkillRow struct {
	Name string `json:"name"`
	// Only filters the targets the skill is offered against: "undead" (lUndead or hUndead monster). A target of an
	// unknown class keeps the skill (never refuse on missing data).
	Only string `json:"only,omitempty"`
	// NoWalk casts the skill from where the hero stands whenever the target is in sight and in the skill's range.
	NoWalk bool `json:"noWalk,omitempty"`
	// KeepFromExploders > 0 backs the hero off to this many subtiles from a monster that explodes or drains when it
	// dies (Target.Explodes: dolls, souls) before the skill is cast, on every difficulty.
	KeepFromExploders int `json:"keepFromExploders,omitempty"`
	// NeedsWorn names an item the hero must wear for a buff cast: "shield".
	NeedsWorn string `json:"needsWorn,omitempty"`
	// MarginSec > 0 replaces combat.buffMarginSec for this buff: the seconds before its real end it is recast.
	MarginSec int `json:"marginSec,omitempty"`
	// MarginPct 1..90 sets the margin as that percent of the buff's real duration instead (Kolbot: 25); wins over
	// MarginSec when both are set. Needs a known real duration, else the knob's recast time applies as before.
	MarginPct int    `json:"marginPct,omitempty"`
	Source    string `json:"source"` // V, S or U first
}

var (
	rowOnly  = map[string]bool{"undead": true}
	rowWorn  = map[string]bool{"shield": true}
	skillRow = func(p *Profile, name string) *SkillRow {
		if p == nil {
			return nil
		}
		for i := range p.SkillRows {
			if p.SkillRows[i].Name == name {
				return &p.SkillRows[i]
			}
		}
		return nil
	}
)

func validateSkillRows(ps []Profile, skills map[string]skillMeta) error {
	for i := range ps {
		p := &ps[i]
		seen := map[string]bool{}
		for _, r := range p.SkillRows {
			switch {
			case r.Name == "" || seen[r.Name]:
				return fmt.Errorf("profile %q: skillRows row %q missing or twice", p.ProfileID(), r.Name)
			case !validSource(r.Source):
				return fmt.Errorf("profile %q: skillRows row %q needs a source tag (V, S or U)", p.ProfileID(), r.Name)
			case r.Only != "" && !rowOnly[r.Only]:
				return fmt.Errorf("profile %q: skillRows row %q: unknown only filter %q", p.ProfileID(), r.Name, r.Only)
			case r.NeedsWorn != "" && !rowWorn[r.NeedsWorn]:
				return fmt.Errorf("profile %q: skillRows row %q: unknown needsWorn %q", p.ProfileID(), r.Name, r.NeedsWorn)
			case r.MarginPct < 0 || r.MarginPct > 90:
				return fmt.Errorf("profile %q: skillRows row %q: marginPct %d outside 0..90", p.ProfileID(), r.Name, r.MarginPct)
			case r.KeepFromExploders < 0 || r.MarginSec < 0:
				return fmt.Errorf("profile %q: skillRows row %q: negative number", p.ProfileID(), r.Name)
			}
			if _, ok := skills[r.Name]; !ok {
				return fmt.Errorf("profile %q: skillRows row %q names no skill in skills.json", p.ProfileID(), r.Name)
			}
			seen[r.Name] = true
		}
	}
	return nil
}

// rowAllows says whether the target filter of the skill's row lets the skill be offered against tg.
func rowAllows(pr *Profile, name string, tg *Target) bool {
	r := skillRow(pr, name)
	if r == nil || r.Only == "" || tg == nil || tg.Mon == nil {
		return true
	}
	switch r.Only {
	case "undead":
		return tg.Mon.LUndead || tg.Mon.HUndead
	}
	return true
}

// filterRows drops from an attack order the skills whose row refuses the target. The slice is copied only when
// something is dropped.
func filterRows(pr *Profile, tg *Target, order []SkillSpec) []SkillSpec {
	if pr == nil || len(pr.SkillRows) == 0 {
		return order
	}
	var out []SkillSpec
	for i, sp := range order {
		if rowAllows(pr, sp.Name, tg) {
			if out != nil {
				out = append(out, sp)
			}
			continue
		}
		if out == nil {
			out = append(make([]SkillSpec, 0, len(order)), order[:i]...)
		}
	}
	if out == nil {
		return order
	}
	return out
}

// rowKeepRange is the hold-off distance a row asks for against tg (0 = none).
func rowKeepRange(pr *Profile, name string, tg *Target) int {
	if r := skillRow(pr, name); r != nil && r.KeepFromExploders > 0 && tg != nil && tg.Explodes {
		return r.KeepFromExploders
	}
	return 0
}

// rowNoWalk says the skill is cast without walking into position.
func rowNoWalk(pr *Profile, name string) bool {
	r := skillRow(pr, name)
	return r != nil && r.NoWalk
}

// wornOK says whether the worn-item precondition of a buff row holds. Unreadable gear never refuses a cast.
func (f *Fighter) wornOK(snap *d2.Snapshot, pr *Profile, name string) bool {
	r := skillRow(pr, name)
	if r == nil || r.NeedsWorn == "" {
		return true
	}
	e, ok := f.EquippedGear(snap)
	if !ok {
		return true
	}
	switch r.NeedsWorn {
	case "shield":
		return e.Offhand != "" && gear.IsA(gear.TypeOf(e.Offhand), "shld")
	}
	return true
}

// buffLimitFor is buffLimit with the row's recast margin (no row: combat.buffMarginSec).
func (f *Fighter) buffLimitFor(p *d2.Player, sp SkillSpec) (time.Duration, bool) {
	return f.buffLimitRow(skillRow(f.profileFor(p), sp.Name), sp)
}

// buffLimitRow applies a row's margin (nil or no margin: combat.buffMarginSec, today's behaviour).
func (f *Fighter) buffLimitRow(r *SkillRow, sp SkillSpec) (time.Duration, bool) {
	if r != nil && (r.MarginSec > 0 || r.MarginPct > 0) {
		return f.buffLimitP(sp, r.MarginSec, r.MarginPct)
	}
	return f.buffLimit(sp)
}
