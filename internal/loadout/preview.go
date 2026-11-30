package loadout

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"

	loadoutdata "d2lod-bot/data/loadout"
	"d2lod-bot/internal/delivery"
)

// The editor's preview (card loadoutpreview, wireframe v2): which row each lane of a list would pick in a synthetic
// situation. It runs the executor's own path: Compile (the rotation the Fighter reads), the word test the Fighter's
// narrowWords uses (FirstFailing / Eligible), the known-skill filter and the first-usable rule per role. Nothing comes
// from the game: the situation is data (data/loadout/preview.json), and it shows a choice, not how a fight goes.

// PreviewSchema names the preview table document.
const PreviewSchema = "didle.preview/1"

// Preview row states.
const (
	RowPicked  = "picked"
	RowSkipped = "skipped"
	RowLater   = "later"
	RowKept    = "kept"
)

// PreviewTable is preview.json.
type PreviewTable struct {
	Schema  string            `json:"schema"`
	Note    string            `json:"note,omitempty"`
	Intro   string            `json:"intro"`
	Tweaks  []Tweak           `json:"tweaks"`
	Presets []SitPreset       `json:"presets"`
	Fail    map[string]string `json:"fail"`
	Says    map[string]string `json:"says"`
}

// Tweak is one dropdown of the situation.
type Tweak struct {
	ID      string        `json:"id"`
	Label   string        `json:"label"`
	Options []TweakOption `json:"options"`
}

// TweakOption sets fields of the situation (keys of sitFields).
type TweakOption struct {
	ID    string             `json:"id"`
	Label string             `json:"label"`
	Set   map[string]float64 `json:"set"`
}

// SitPreset is one sample situation: an option per tweak.
type SitPreset struct {
	ID     string            `json:"id"`
	Label  string            `json:"label"`
	Tweaks map[string]string `json:"tweaks"`
}

// sitFields are the situation fields a tweak option may set.
var sitFields = map[string]func(s *Situation, v float64){
	"life":     func(s *Situation, v float64) { s.LifePct = int(v) },
	"mana":     func(s *Situation, v float64) { s.ManaPct = int(v) },
	"crowd":    func(s *Situation, v float64) { s.Crowd = int(v) },
	"dist":     func(s *Situation, v float64) { s.TargetDist = v },
	"nearest":  func(s *Situation, v float64) { s.Nearest = v },
	"casts":    func(s *Situation, v float64) { s.CastsOnTarget = int(v) },
	"champion": func(s *Situation, v float64) { s.TargetChampion = v != 0 },
	"boss":     func(s *Situation, v float64) { s.TargetBoss = v != 0 },
	"elite":    func(s *Situation, v float64) { s.TargetElite = v != 0 },
}

// previewSays are the row reasons the table must carry.
var previewSays = []string{"picked", "pickedPlain", "approach", "later", "notLearned", "noMana", "kept", "blocked",
	"moveLane", "rule", "inactive", "unknownWord", "otherClass"}

// ParsePreview decodes and validates a preview table strictly; every error names the entry.
func ParsePreview(b []byte) (*PreviewTable, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var t PreviewTable
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("loadout preview: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("loadout preview: trailing data after the object")
	}
	if t.Schema != PreviewSchema {
		return nil, fmt.Errorf("loadout preview: schema %q, want %q", t.Schema, PreviewSchema)
	}
	if t.Intro == "" || len(t.Tweaks) == 0 || len(t.Presets) == 0 {
		return nil, errors.New("loadout preview: needs an intro, tweaks and presets")
	}
	for _, tw := range t.Tweaks {
		if tw.ID == "" || tw.Label == "" || len(tw.Options) == 0 {
			return nil, fmt.Errorf("loadout preview: tweak %q needs an id, a label and options", tw.ID)
		}
		for _, o := range tw.Options {
			for k := range o.Set {
				if sitFields[k] == nil {
					return nil, fmt.Errorf("loadout preview: tweak %q option %q sets %q, not a situation field", tw.ID, o.ID, k)
				}
			}
		}
	}
	for _, p := range t.Presets {
		if _, err := t.choices(p.Tweaks); err != nil || len(p.Tweaks) != len(t.Tweaks) {
			return nil, fmt.Errorf("loadout preview: preset %q must pick one known option of every tweak (%v)", p.ID, err)
		}
	}
	for _, k := range previewSays {
		if t.Says[k] == "" {
			return nil, fmt.Errorf("loadout preview: says has no %q", k)
		}
	}
	words, err := ShippedWords()
	if err != nil {
		return nil, err
	}
	for _, d := range words.List {
		if t.Fail[d.ID] == "" {
			return nil, fmt.Errorf("loadout preview: fail has no text for the word %q", d.ID)
		}
	}
	return &t, nil
}

var (
	previewOnce sync.Once
	previewTbl  *PreviewTable
	previewErr  error
)

// ShippedPreview is the embedded preview table (parsed once).
func ShippedPreview() (*PreviewTable, error) {
	previewOnce.Do(func() { previewTbl, previewErr = ParsePreview(loadoutdata.Preview) })
	return previewTbl, previewErr
}

func (t *PreviewTable) option(tweak, id string) (TweakOption, bool) {
	for _, tw := range t.Tweaks {
		if tw.ID != tweak {
			continue
		}
		for _, o := range tw.Options {
			if o.ID == id {
				return o, true
			}
		}
	}
	return TweakOption{}, false
}

func (t *PreviewTable) choices(c map[string]string) (map[string]string, error) {
	for k, v := range c {
		if _, ok := t.option(k, v); !ok {
			return nil, fmt.Errorf("no option %q for %q", v, k)
		}
	}
	return c, nil
}

// Situation resolves a preset (its id, "" for none) with the given tweaks on top into the situation and the full set of
// choices. Every tweak must end up with an option; an unknown preset, tweak or option is an error naming it.
func (t *PreviewTable) Situation(preset string, tweaks map[string]string) (Situation, map[string]string, error) {
	ch := map[string]string{}
	if preset != "" {
		i := slices.IndexFunc(t.Presets, func(p SitPreset) bool { return p.ID == preset })
		if i < 0 {
			return Situation{}, nil, fmt.Errorf("loadout preview: no preset %q", preset)
		}
		for k, v := range t.Presets[i].Tweaks {
			ch[k] = v
		}
	}
	for k, v := range tweaks {
		if _, ok := t.option(k, v); !ok {
			return Situation{}, nil, fmt.Errorf("loadout preview: no option %q for %q", v, k)
		}
		ch[k] = v
	}
	s := Situation{Fight: true, Target: true, NearestKnown: true}
	for _, tw := range t.Tweaks {
		o, ok := t.option(tw.ID, ch[tw.ID])
		if !ok {
			return Situation{}, nil, fmt.Errorf("loadout preview: nothing chosen for %q", tw.ID)
		}
		for k, v := range o.Set {
			sitFields[k](&s, v)
		}
	}
	return s, ch, nil
}

// PreviewRow is one row of the list in the preview.
type PreviewRow struct {
	Slot  int    `json:"slot"` // 0-based position in the list (own) or in the followed stage
	Skill string `json:"skill"`
	State string `json:"state"`
	Why   string `json:"why"`
}

// PreviewLane is one lane: its rows in list order and the row it picks ("" none: the plain attack or no aura).
type PreviewLane struct {
	Lane     string       `json:"lane"`
	Pick     string       `json:"pick"`
	PickSlot int          `json:"pickSlot"`
	Approach bool         `json:"approach,omitempty"` // the pick is used next to the target: the hero walks up first
	Rows     []PreviewRow `json:"rows"`
}

// PreviewResult is the whole answer, lanes in the order cast, aura, move (a lane without rows is left out, except cast).
type PreviewResult struct {
	Lanes []PreviewLane `json:"lanes"`
}

// Pick returns the pick of a lane ("" none).
func (r PreviewResult) Pick(lane string) string {
	for _, l := range r.Lanes {
		if l.Lane == lane {
			return l.Pick
		}
	}
	return ""
}

type previewEntry struct {
	slot  int
	skill string
	lane  string
	sl    *delivery.Slot
	note  string
}

// Preview says which row each lane of f would pick in s for a hero of heroClass at clvl who knows the skills of known.
// It is a pure function: same inputs, same answer.
func Preview(t *PreviewTable, f *File, heroClass string, caps *Caps, lib *Library, clvl int, known func(string) bool, s Situation) (PreviewResult, error) {
	c, err := Compile(f, heroClass, caps, lib, clvl, known)
	if err != nil {
		return PreviewResult{}, err
	}
	var es []previewEntry
	if c.Origin == OriginOwn {
		notes := map[int]string{}
		for _, n := range c.Notes {
			notes[n.Slot] = n.Code
		}
		j := 0
		for i, fs := range f.Slots {
			e := previewEntry{slot: i, skill: fs.Skill}
			if code, ok := notes[i]; ok {
				e.note = code
				u, _ := caps.Use(fs.Skill)
				e.lane = u.Lane
				if e.lane == "" {
					e.lane = LaneCast
				}
			} else {
				e.sl = &c.Rotation.Slots[j]
				j++
			}
			es = append(es, e)
		}
	} else {
		for i := range c.Rotation.Slots {
			es = append(es, previewEntry{slot: i, skill: c.Rotation.Slots[i].Skill, sl: &c.Rotation.Slots[i]})
		}
	}
	lanes := map[string]*PreviewLane{}
	order := []string{LaneCast, LaneAura, LaneMove}
	for _, l := range order {
		lanes[l] = &PreviewLane{Lane: l, PickSlot: -1}
	}
	for _, e := range es {
		if e.sl != nil {
			e.lane = LaneCast
			if e.sl.Role == delivery.RoleAura {
				e.lane = LaneAura
			}
		}
		l := lanes[e.lane]
		if l == nil {
			l = lanes[LaneCast]
		}
		state, why := t.judge(e, l, caps, heroClass, known, s)
		if state == RowPicked {
			l.Pick, l.PickSlot = e.skill, e.slot
			row, _ := caps.Row(e.skill)
			if row.Contact() && s.TargetDist > float64(row.Delivery.Reach.Range) {
				l.Approach, why = true, t.Says["approach"]
			}
		}
		l.Rows = append(l.Rows, PreviewRow{Slot: e.slot, Skill: e.skill, State: state, Why: why})
	}
	var out PreviewResult
	for _, n := range order {
		if l := lanes[n]; n == LaneCast || len(l.Rows) > 0 {
			out.Lanes = append(out.Lanes, *l)
		}
	}
	return out, nil
}

// judge is the state of one row, in the order the executor applies its rules.
func (t *PreviewTable) judge(e previewEntry, l *PreviewLane, caps *Caps, heroClass string, known func(string) bool, s Situation) (string, string) {
	switch e.note {
	case "":
	case NoteMoveLane:
		return RowSkipped, t.Says["moveLane"]
	case NoteWordInactive:
		return RowSkipped, t.Says["inactive"]
	case CodeWordUnknown:
		return RowSkipped, t.Says["unknownWord"]
	default:
		if row, ok := caps.Row(e.skill); !ok || (row.Class != "" && row.Class != heroClass) {
			return RowSkipped, t.Says["otherClass"]
		}
		return RowSkipped, t.Says["blocked"]
	}
	switch {
	case known != nil && !known(e.skill):
		return RowSkipped, t.Says["notLearned"]
	case e.sl.Role == delivery.RoleUpkeep:
		if c, failed := FirstFailing(*e.sl, s); failed {
			return RowSkipped, t.failText(c)
		}
		return RowKept, t.Says["kept"]
	case l.Pick != "":
		return RowLater, t.Says["later"]
	case e.sl.When != (delivery.When{}):
		return RowSkipped, t.Says["rule"]
	}
	if c, failed := FirstFailing(*e.sl, s); failed {
		return RowSkipped, t.failText(c)
	}
	if row, _ := caps.Row(e.skill); e.sl.Role == delivery.RoleAttack && row.Mana != nil && s.ManaPct == 0 {
		return RowSkipped, t.Says["noMana"]
	}
	if len(e.sl.Conds) > 0 {
		return RowPicked, t.Says["picked"]
	}
	return RowPicked, t.Says["pickedPlain"]
}

func (t *PreviewTable) failText(c delivery.Cond) string {
	if s := t.Fail[c.Word]; s != "" {
		return s
	}
	return t.Says["unknownWord"]
}
