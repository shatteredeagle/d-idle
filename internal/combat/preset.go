package combat

import (
	"fmt"

	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
)

// Preset writes the profile as a loadout preset (card loadoutmodel): one stage per level band, each holding what
// Rotation says for that band (the attack list with Avoid applied, the buff groups, the band's aura ladder or the
// profile's), plus a last stage with no attacks when no band is a catch-all. The golden test in preset_test.go
// holds Preset().At equal to Rotation at every level, so a hero that follows its example plays exactly as today.
func (p *Profile) Preset() *loadout.Preset {
	out := &loadout.Preset{ID: p.ProfileID(), Class: p.Class}
	catchAll := false
	for i := range p.Bands {
		b := &p.Bands[i]
		var attack []string
		for _, n := range b.Attack {
			if !p.skips(n) {
				attack = append(attack, n)
			}
		}
		aura := b.Aura
		if len(aura) == 0 {
			aura = p.Aura
		}
		out.Stages = append(out.Stages, loadout.Stage{FromLevel: b.MinLevel, Requires: b.Requires, Slots: p.presetSlots(attack, aura)})
		if b.MinLevel <= 1 && b.Requires == "" {
			catchAll = true
			break // later bands are never reached
		}
	}
	if !catchAll {
		out.Stages = append(out.Stages, loadout.Stage{Slots: p.presetSlots(nil, p.Aura)})
	}
	return out
}

func (p *Profile) presetSlots(attack []string, aura []AuraPref) []delivery.Slot {
	var s []delivery.Slot
	for _, n := range attack {
		s = append(s, delivery.Slot{Skill: n, Role: delivery.RoleAttack})
	}
	for g, names := range p.Buffs {
		for _, n := range names {
			if !Blocked(n) {
				s = append(s, delivery.Slot{Skill: n, Role: delivery.RoleUpkeep, Group: g})
			}
		}
	}
	for _, a := range aura {
		if Blocked(a.Name) {
			continue
		}
		s = append(s, delivery.Slot{Skill: a.Name, Role: delivery.RoleAura,
			When: delivery.When{HeroLifeBelowPct: a.RestLifePct, FightHeroLifeBelowPct: a.FightLifePct, FightMaxPotions: a.MaxPotions, CrowdKnob: a.NeedsCrowd, TargetNotImmuneTo: a.Elem,
				HeroManaBelowPct: a.RestManaPct, MinCorpses: a.MinCorpses, Travel: a.Travel, WhenPoisoned: a.WhenPoisoned}})
	}
	return s
}

// ClassLibrary is the preset library of a class for a hero whose build selects profile example: the example is that
// profile (the one the Fighter plays today), every profile of the class is a preset by its id. auto may be nil.
// A profile of another class is an error that names both.
func ClassLibrary(example *Profile, auto func() (*loadout.Preset, error)) (*loadout.Library, error) {
	if example == nil || example.Class == "" || example == noProfile {
		return nil, fmt.Errorf("combat: no example profile for the loadout library")
	}
	lib := &loadout.Library{Class: example.Class, Example: example.Preset(), Presets: map[string]*loadout.Preset{}, Auto: auto}
	for i := range Profiles() {
		if pr := &Profiles()[i]; pr.Class == example.Class {
			lib.Presets[pr.ProfileID()] = pr.Preset()
		}
	}
	return lib, nil
}
