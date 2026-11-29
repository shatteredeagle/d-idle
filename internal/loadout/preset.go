package loadout

import (
	"fmt"
	"slices"

	"d2lod-bot/internal/delivery"
)

// Preset is a shipped cast order: the class example, another profile of the class, or Auto. It keeps stages (a
// profile's level bands order the same skills differently); an own loadout is one list.
type Preset struct {
	ID     string  `json:"id"`
	Class  string  `json:"class"`
	Stages []Stage `json:"stages"`
}

// Stage is one band of a preset: the first stage reached whose Requires skill is known wins (the band rule of
// combat.Profile). Slots are compiled slots, conditions included (they are the profile's rules today).
type Stage struct {
	FromLevel int             `json:"fromLevel"`
	Requires  string          `json:"requires,omitempty"`
	Slots     []delivery.Slot `json:"slots"`
}

// At returns the rotation of the stage the hero is in; the empty rotation when no stage is reached.
func (p *Preset) At(clvl int, known func(string) bool) delivery.Rotation {
	for _, s := range p.Stages {
		if clvl >= s.FromLevel && (s.Requires == "" || known(s.Requires)) {
			return delivery.Rotation{Slots: slices.Clone(s.Slots)}
		}
	}
	return delivery.Rotation{}
}

// AutoPreset wraps the planner's derivation (agency.Plan.Rotation) as a one-stage preset. Auto carries no conditions.
func AutoPreset(class string, r delivery.Rotation) *Preset {
	return &Preset{ID: FollowAuto, Class: class, Stages: []Stage{{Slots: slices.Clone(r.Slots)}}}
}

// Library is what one class offers a hero: its example (the profile the hero's build selects today), the other
// presets by id, and Auto (nil when no planner is wired). Example and Auto are computed per call by the caller.
type Library struct {
	Class   string
	Example *Preset
	Presets map[string]*Preset
	Auto    func() (*Preset, error)
}

// Origin says where a compiled rotation came from; the breaker and the death autopsy read it.
type Origin string

const (
	OriginExample Origin = "example"
	OriginPreset  Origin = "preset"
	OriginAuto    Origin = "auto"
	OriginOwn     Origin = "own"
)

// Experimental reports whether the origin is a list no profile ever gave: the expectation breaker acts there first
// (design Q6, user 2026-11-28: own or Auto loadouts only).
func (o Origin) Experimental() bool { return o == OriginOwn || o == OriginAuto }

// Note is one fact about a compiled own list, for the editor and the log: a slot that was left out and why.
type Note struct {
	Slot  int    `json:"slot"`
	Skill string `json:"skill"`
	Code  string `json:"code"`
	Text  string `json:"text"`
}

// Note codes.
const (
	NoteUnsupported = "not_supported_yet"
	NoteMoveLane    = "move_lane"
)

// Compiled is the result of Compile.
type Compiled struct {
	Rotation delivery.Rotation
	Origin   Origin
	Notes    []Note
}

// Compile turns the file into the rotation the Fighter reads at a character level. known says which skills the hero
// has (a preset stage's Requires); an own list keeps slots the hero has not learned, the Fighter skips them. A slot
// that cannot be played is never compiled, whatever the file says, and leaves a note. A file for another class is an
// error that names both classes; there is no fallback to another class.
func Compile(f *File, heroClass string, caps *Caps, lib *Library, clvl int, known func(string) bool) (Compiled, error) {
	if f.Class != heroClass {
		return Compiled{}, fmt.Errorf("loadout: %s: the file is for class %q, the hero is %q", CodeClassMismatch, f.Class, heroClass)
	}
	if lib == nil || lib.Class != heroClass {
		return Compiled{}, fmt.Errorf("loadout: no preset library for class %q", heroClass)
	}
	preset := func(p *Preset, o Origin, what string) (Compiled, error) {
		if p == nil {
			return Compiled{}, fmt.Errorf("loadout: %s: class %q has no %s", CodeFollowUnknown, heroClass, what)
		}
		if p.Class != heroClass {
			return Compiled{}, fmt.Errorf("loadout: preset %q is for class %q, the hero is %q", p.ID, p.Class, heroClass)
		}
		return Compiled{Rotation: p.At(clvl, known), Origin: o}, nil
	}
	switch {
	case f.Follow == FollowExample:
		return preset(lib.Example, OriginExample, "example")
	case f.Follow == FollowAuto:
		if lib.Auto == nil {
			return Compiled{}, fmt.Errorf("loadout: %s: class %q has no Auto preset here", CodeFollowUnknown, heroClass)
		}
		p, err := lib.Auto()
		if err != nil {
			return Compiled{}, fmt.Errorf("loadout: auto for class %q: %w", heroClass, err)
		}
		return preset(p, OriginAuto, "Auto preset")
	case f.PresetID() != "":
		return preset(lib.Presets[f.PresetID()], OriginPreset, "preset "+f.PresetID())
	case f.Follow != FollowOwn:
		return Compiled{}, fmt.Errorf("loadout: %s: follow %q", CodeFollowUnknown, f.Follow)
	}
	out := Compiled{Origin: OriginOwn}
	for i, s := range f.Slots {
		if len(s.When) > 0 { // words only narrow: a word this build does not know makes the slot never apply
			if !wordsKnown(s.When) {
				out.Notes = append(out.Notes, Note{i, s.Skill, CodeWordUnknown, "a word this build does not know"})
				continue
			}
			// no predicate is read yet (activePredicates is empty): the slot plays as without its words
			out.Notes = append(out.Notes, Note{i, s.Skill, NoteWordInactive, "not active yet: this slot plays as without its words"})
		}
		row, ok := caps.Row(s.Skill)
		if !ok || (row.Class != "" && row.Class != heroClass) {
			out.Notes = append(out.Notes, Note{i, s.Skill, NoteUnsupported, "not a skill of class " + heroClass})
			continue
		}
		u, why := caps.Use(s.Skill)
		switch {
		case u.Lane == LaneMove:
			out.Notes = append(out.Notes, Note{i, s.Skill, NoteMoveLane, "the move lane closes gaps by its own rules"})
		case u.Role == "":
			out.Notes = append(out.Notes, Note{i, s.Skill, NoteUnsupported, "not supported yet: " + why})
		default:
			sl := delivery.Slot{Skill: s.Skill, Role: u.Role}
			if u.Role == delivery.RoleUpkeep {
				sl.Group = i // every Keep-up slot of an own list is its own group: no alternatives without a word
			}
			out.Rotation.Slots = append(out.Rotation.Slots, sl)
		}
	}
	return out, nil
}
