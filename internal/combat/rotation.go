package combat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
)

// Rotation is the profile written as a delivery.Rotation for a character level: the attack names of the active band
// (Avoid and blocked skills left out), the buff groups and the aura ladder. It is the adapter of card dlv-rotation: the Fighter reads
// slots, and the result equals what AttackNames, Buffs and AuraLadder said (golden test in rotation_test.go).
func (p *Profile) Rotation(clvl int, known func(string) bool) delivery.Rotation {
	var r delivery.Rotation
	for _, n := range p.AttackNames(clvl, known) {
		r.Slots = append(r.Slots, delivery.Slot{Skill: n, Role: delivery.RoleAttack})
	}
	for g, names := range p.Buffs {
		for _, n := range names {
			if !Blocked(n) {
				r.Slots = append(r.Slots, delivery.Slot{Skill: n, Role: delivery.RoleUpkeep, Group: g})
			}
		}
	}
	for _, a := range p.AuraLadder(clvl, known) {
		if Blocked(a.Name) {
			continue
		}
		r.Slots = append(r.Slots, delivery.Slot{Skill: a.Name, Role: delivery.RoleAura,
			When: delivery.When{HeroLifeBelowPct: a.RestLifePct, FightHeroLifeBelowPct: a.FightLifePct, FightMaxPotions: a.MaxPotions, CrowdKnob: a.NeedsCrowd, TargetNotImmuneTo: a.Elem,
				HeroManaBelowPct: a.RestManaPct, MinCorpses: a.MinCorpses, Travel: a.Travel, WhenPoisoned: a.WhenPoisoned}})
	}
	return r
}

// auraPrefs turns the aura slots of a rotation back into the ladder entries the aura code reads.
func auraPrefs(r delivery.Rotation) []AuraPref {
	var out []AuraPref
	for _, s := range r.Of(delivery.RoleAura) {
		out = append(out, AuraPref{Name: s.Skill, Elem: s.When.TargetNotImmuneTo, RestLifePct: s.When.HeroLifeBelowPct, FightLifePct: s.When.FightHeroLifeBelowPct, MaxPotions: s.When.FightMaxPotions, NeedsCrowd: s.When.CrowdKnob,
			RestManaPct: s.When.HeroManaBelowPct, MinCorpses: s.When.MinCorpses, Travel: s.When.Travel, WhenPoisoned: s.When.WhenPoisoned})
	}
	return out
}

// Slot roles of Profile.Slots (card slotwhen). They are the three special attacks the fight used to name in Go: the
// opener cast first on a boss or elite, the crowd cast from the spot, and the fallback when no band attack can hurt
// the target. The skill name is the row's, never the code's; a profile without the row never plays the slot.
const (
	SlotOpener   = "opener"
	SlotCrowd    = "crowd"
	SlotFallback = "fallback"
)

// SlotRow is one row of Profile.Slots. A When field left out keeps today's knob (combat.staticCasts, staticFloor*),
// so the Sorceress rows state the shape and the numbers stay with the knobs.
type SlotRow struct {
	Skill  string              `json:"skill"`
	Role   string              `json:"role"`
	When   delivery.AttackWhen `json:"when,omitzero"`
	Source string              `json:"source"` // V, S or U first
}

// slotRow is the profile's row for a role, nil when it has none.
func (p *Profile) slotRow(role string) *SlotRow {
	if p == nil {
		return nil
	}
	for i := range p.Slots {
		if p.Slots[i].Role == role {
			return &p.Slots[i]
		}
	}
	return nil
}

// validateSlots names the profile and the row of the first bad slot row or band condition.
func validateSlots(ps []Profile, skills map[string]skillMeta) error {
	for i := range ps {
		p := &ps[i]
		seen := map[string]bool{}
		for _, r := range p.Slots {
			w := r.When
			var err error
			switch {
			case seen[r.Role]:
				err = fmt.Errorf("role %q twice", r.Role)
			case r.Role != SlotOpener && r.Role != SlotCrowd && r.Role != SlotFallback:
				err = fmt.Errorf("unknown role %q (opener, crowd, fallback)", r.Role)
			case !validSource(r.Source):
				err = fmt.Errorf("needs a source tag (V, S or U)")
			case r.Role == SlotOpener && (w.CrowdWithin != nil || w.OnlyWhenBlocked):
				err = fmt.Errorf("an opener takes targetIs, targetLifeAbovePct and maxCastsPerTarget only")
			case r.Role == SlotCrowd && (w.CrowdWithin == nil || len(w.TargetIs) > 0 || len(w.TargetLifeAbovePct) > 0 || w.MaxCastsPerTarget != nil || w.OnlyWhenBlocked):
				err = fmt.Errorf("a crowd row takes crowdWithin only")
			case r.Role == SlotFallback && (!w.OnlyWhenBlocked || w.CrowdWithin != nil || len(w.TargetLifeAbovePct) > 0 || w.MaxCastsPerTarget != nil):
				err = fmt.Errorf("a fallback row takes onlyWhenBlocked (true), and targetIs, only")
			default:
				err = w.Validate()
			}
			if _, ok := skills[r.Skill]; err == nil && !ok {
				err = fmt.Errorf("skill %q is not in skills.json", r.Skill)
			}
			if err != nil {
				return fmt.Errorf("profile %q: slots row %q: %w", p.ProfileID(), r.Skill, err)
			}
			seen[r.Role] = true
		}
		for _, b := range p.Bands {
			for name, w := range b.When {
				if err := w.Validate(); err != nil {
					return fmt.Errorf("profile %q: band %d attack %q: %w", p.ProfileID(), b.MinLevel, name, err)
				}
				if !slices.Contains(b.Attack, name) {
					return fmt.Errorf("profile %q: band %d: when for %q, which is not in its attack list", p.ProfileID(), b.MinLevel, name)
				}
			}
		}
	}
	return nil
}

// UnmarshalJSON reads a band whose attack entries are a skill name or an object {"skill", "when"}; the names stay in
// Attack (every reader keeps working) and the conditions land in When by name.
func (b *Band) UnmarshalJSON(raw []byte) error {
	type plain Band
	aux := struct {
		*plain
		Attack []json.RawMessage `json:"attack"`
	}{plain: (*plain)(b)}
	if err := json.Unmarshal(raw, &aux); err != nil {
		return err
	}
	b.Attack, b.When = nil, nil
	for _, e := range aux.Attack {
		var name string
		if json.Unmarshal(e, &name) == nil {
			b.Attack = append(b.Attack, name)
			continue
		}
		var o struct {
			Skill string              `json:"skill"`
			When  delivery.AttackWhen `json:"when"`
		}
		dec := json.NewDecoder(bytes.NewReader(e))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&o); err != nil || o.Skill == "" {
			return fmt.Errorf("band attack entry %s is neither a skill name nor {skill, when}", e)
		}
		b.Attack = append(b.Attack, o.Skill)
		if b.When == nil {
			b.When = map[string]delivery.AttackWhen{}
		}
		b.When[o.Skill] = o.When
	}
	return nil
}

var diffNames = map[d2.Difficulty]string{d2.Normal: "normal", d2.Nightmare: "nightmare", d2.Hell: "hell"}

// filterWhen drops from an attack order the band entries whose condition does not hold for the target: kind, life,
// the casts already made on it, the crowd around the hero (crowd counts the hostiles within a radius) and, for an
// onlyWhenBlocked entry, whether the other entries are all immune. The slice is copied only when something goes.
func filterWhen(b *Band, order []SkillSpec, tg *Target, diff d2.Difficulty, casts func(string) int, crowd func(radius int) int) []SkillSpec {
	if b == nil || len(b.When) == 0 {
		return order
	}
	var rest []SkillSpec
	for _, sp := range order {
		if !b.When[sp.Name].OnlyWhenBlocked {
			rest = append(rest, sp)
		}
	}
	keep := make([]SkillSpec, 0, len(order))
	for _, sp := range order {
		if whenHolds(b.When[sp.Name], tg, diff, casts(sp.Name), crowd, rest) {
			keep = append(keep, sp)
		}
	}
	if len(keep) == len(order) {
		return order
	}
	return keep
}

func whenHolds(w delivery.AttackWhen, tg *Target, diff d2.Difficulty, casts int, crowd func(int) int, rest []SkillSpec) bool {
	if !w.TargetOK(tg.Boss, tg.Elite) {
		return false
	}
	if floor, ok := w.LifeAbove(diffNames[diff]); ok && tg.LifePct <= floor {
		return false
	}
	if w.MaxCastsPerTarget != nil && casts >= *w.MaxCastsPerTarget {
		return false
	}
	if w.CrowdWithin != nil && !w.CrowdOK(crowd(w.CrowdWithin.Radius)) {
		return false
	}
	if w.OnlyWhenBlocked {
		if _, why := PickAttack(rest, tg, 1<<20, nil); why != PickImmune {
			return false
		}
	}
	return true
}

// whenOrder applies the active band's conditions to an attack order for one target.
func (f *Fighter) whenOrder(snap *d2.Snapshot, p *d2.Player, pr *Profile, tg *Target, tr *track, order []SkillSpec) []SkillSpec {
	known := KnownSkills(p, f.cat, f.keys)
	b := pr.band(p.Level, func(n string) bool { _, ok := known[n]; return ok })
	crowd := func(radius int) int {
		n := 0
		for _, h := range Hostiles(snap, f.hostileCtx(p)) {
			if h.Dist > float64(radius) {
				break
			}
			n++
		}
		return n
	}
	return filterWhen(b, order, tg, p.Difficulty, func(n string) int { return tr.bySkill[n] }, crowd)
}
