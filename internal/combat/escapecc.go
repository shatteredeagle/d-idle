package combat

import (
	"context"
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Escape crowd control (card escapecc; idea from the Kolbot SoloPlay town-chicken worker, rule and data ours). A pinned
// hero that is about to leave by portal first casts one crowd-control skill (Howl, Terror) so the cast that follows is
// not interrupted. The skill is a profile row (Profile.EscapeCC), resolved by name from the character: a character without
// the skill, or too little mana, skips it. It is cast at most once per portal attempt, and never while the nearest
// hostile is a boss (those are immune or ignore it, and the cast only costs a hit). UNVERIFIED live: whether it lowers
// deaths in a crowd; the card only lands the rule.

// EscapeCCRule is one escape crowd control row.
type EscapeCCRule struct {
	Name   string `json:"name"`
	Source string `json:"source"` // V, S or U first
}

// validateEscapeCC checks the rows at load time (a name is resolved against the character at run time): an error names the profile and the row.
func validateEscapeCC(ps []Profile) error {
	for i := range ps {
		p := &ps[i]
		seen := map[string]bool{}
		for _, r := range p.EscapeCC {
			switch {
			case r.Name == "" || seen[r.Name]:
				return fmt.Errorf("profile %q: escapeCC row %q missing or twice", p.ProfileID(), r.Name)
			case !validSource(r.Source):
				return fmt.Errorf("profile %q: escapeCC row %q needs a source tag (V, S or U)", p.ProfileID(), r.Name)
			}
			seen[r.Name] = true
		}
	}
	return nil
}

// escapeCCPick is the skill to cast before the portal: the first row the character knows and can afford, cast at the
// nearest hostile; ok false when there is none, no hostile, or the nearest hostile is a boss.
func escapeCCPick(rows []EscapeCCRule, known map[string]SkillSpec, p *d2.Player, hs []Target) (SkillSpec, input.Point, bool) {
	if len(hs) == 0 || p == nil {
		return SkillSpec{}, input.Point{}, false
	}
	near := hs[0]
	for _, h := range hs[1:] {
		if h.Dist < near.Dist {
			near = h
		}
	}
	if near.Boss {
		return SkillSpec{}, input.Point{}, false
	}
	for _, r := range rows {
		sp, ok := known[r.Name]
		if !ok || Blocked(r.Name) || (p.MaxMana > 0 && p.Mana < sp.Cost) {
			continue
		}
		return sp, input.Point{X: near.Unit.X, Y: near.Unit.Y}, true
	}
	return SkillSpec{}, input.Point{}, false
}

// escapeCC casts the profile's crowd control row once before a portal; it reports whether a cast was made. A failed cast
// is logged and never blocks the portal.
func (f *Fighter) escapeCC(ctx context.Context, snap *d2.Snapshot, hs []Target) bool {
	p := snap.Player
	if p == nil || p.InTown() {
		return false
	}
	rows := f.profileFor(p).EscapeCC
	if len(rows) == 0 {
		return false
	}
	sp, at, ok := escapeCCPick(rows, KnownSkills(p, f.cat, f.keys), p, hs)
	if !ok {
		return false
	}
	if err := f.cast(snap, sp, at); err != nil {
		f.info("escape cc: cast failed", "skill", sp.Name, "err", err)
		return false
	}
	f.info("escape cc: cast before the portal", "skill", sp.Name)
	_ = f.sleep(ctx, ms(f.tune().CastGapMs))
	return true
}
