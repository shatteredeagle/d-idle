package effcfg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"d2lod-bot/internal/automation"
)

// Feature is one player-facing feature the release notes advertise and what must be ON in the app preset for it to work.
// An entry with no requirement is an error: a feature that checks nothing is a claim.
type Feature struct {
	ID      string             `json:"id"`
	Title   string             `json:"title"`
	Knobs   map[string]float64 `json:"knobs,omitempty"`   // resolved knob values the app config must have (with Unlock: the values when unlocked)
	Unlock  string             `json:"unlock,omitempty"`  // an earned automation (data/unlocks/automations.json): off in the app config, Knobs are what the unlock lays
	Flags   []string           `json:"flags,omitempty"`   // d2d flags that must be in the app argv
	Caps    []string           `json:"caps,omitempty"`    // engine capabilities `caps` must list (checked live by CheckCaps)
	Overlay bool               `json:"overlay,omitempty"` // d.idle mode (the table overlay) must be on
	Notes   string             `json:"notes,omitempty"`   // where the decision or the release note line is
}

// Off is a feature that is OFF on purpose; Reason is the honest text. Knobs and FlagsAbsent are asserted like a feature's.
type Off struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Reason      string             `json:"reason"`
	Knobs       map[string]float64 `json:"knobs,omitempty"`
	FlagsAbsent []string           `json:"flags_absent,omitempty"`
	Setting     map[string]bool    `json:"setting,omitempty"` // bundle setting defaults (checked by cmd/didlebundle's test)
}

// Features is release/features.json.
type Features struct {
	Schema     int       `json:"schema"`
	Features   []Feature `json:"features"`
	Off        []Off     `json:"off"`
	NeverFlags []string  `json:"never_flags"` // lab-only flags the app argv must never carry
}

// LoadFeatures reads and validates a features file strictly (unknown fields are errors).
func LoadFeatures(path string) (Features, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Features{}, fmt.Errorf("effcfg: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f Features
	if err := dec.Decode(&f); err != nil {
		return Features{}, fmt.Errorf("effcfg: %s: %w", path, err)
	}
	return f, f.validate()
}

func (f Features) validate() error {
	if f.Schema != Schema {
		return fmt.Errorf("effcfg: features schema %d, want %d", f.Schema, Schema)
	}
	if len(f.Features) == 0 {
		return fmt.Errorf("effcfg: features file lists no feature (a missing list must not pass)")
	}
	seen := map[string]bool{}
	for _, x := range f.Features {
		if x.ID == "" || x.Title == "" {
			return fmt.Errorf("effcfg: a feature has no id or title: %+v", x)
		}
		if seen[x.ID] {
			return fmt.Errorf("effcfg: duplicate id %q", x.ID)
		}
		seen[x.ID] = true
		if len(x.Knobs)+len(x.Flags)+len(x.Caps) == 0 && !x.Overlay {
			return fmt.Errorf("effcfg: feature %q requires nothing; a feature that checks nothing is a claim", x.ID)
		}
	}
	for _, x := range f.Off {
		if x.ID == "" || x.Reason == "" {
			return fmt.Errorf("effcfg: an off entry needs an id and a reason: %+v", x)
		}
		if seen[x.ID] {
			return fmt.Errorf("effcfg: duplicate id %q", x.ID)
		}
		seen[x.ID] = true
		if len(x.Knobs)+len(x.FlagsAbsent)+len(x.Setting) == 0 {
			return fmt.Errorf("effcfg: off entry %q checks nothing", x.ID)
		}
	}
	return nil
}

// ExpectedCaps is the sorted union of the capabilities the features need.
func (f Features) ExpectedCaps() []string {
	set := map[string]bool{}
	for _, x := range f.Features {
		for _, c := range x.Caps {
			set[c] = true
		}
	}
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// Check asserts every feature against c (the app config) and returns one message per miss, each naming the feature and what
// is missing. An empty result means every feature holds.
func (f Features) Check(c Config) []string {
	var bad []string
	add := func(id, format string, a ...any) {
		bad = append(bad, fmt.Sprintf("feature %q: "+format, append([]any{id}, a...)...))
	}
	if c.Mode != ModeApp {
		return []string{fmt.Sprintf("config mode is %q: features are asserted against the app config only", c.Mode)}
	}
	cat, cerr := automation.Shipped()
	for _, x := range f.Features {
		if x.Unlock != "" {
			a, ok := cat.Find(x.Unlock)
			switch {
			case cerr != nil:
				add(x.ID, "unlock catalog: %v", cerr)
			case !ok:
				add(x.ID, "unlock %q is not in data/unlocks/automations.json", x.Unlock)
			}
			for _, k := range sortedKeys(x.Knobs) {
				got, known := c.Knobs[k]
				switch {
				case !known:
					add(x.ID, "knob %s does not exist (renamed or retired?)", k)
				case ok && a.Knobs[k] != x.Knobs[k]:
					add(x.ID, "unlock %s lays knob %s as %v, the feature says %v", x.Unlock, k, a.Knobs[k], x.Knobs[k])
				case got.Value == x.Knobs[k]:
					add(x.ID, "knob %s is already %v in the app config, but the feature is an unlock (locked by default)", k, got.Value)
				}
			}
			continue
		}
		for _, k := range sortedKeys(x.Knobs) {
			got, ok := c.Knobs[k]
			switch {
			case !ok:
				add(x.ID, "knob %s does not exist (renamed or retired?)", k)
			case got.Value != x.Knobs[k]:
				add(x.ID, "knob %s is %v (%s), needs %v", k, got.Value, got.Source, x.Knobs[k])
			}
		}
		for _, fl := range x.Flags {
			if !slices.Contains(c.Engine.Argv, fl) {
				add(x.ID, "d2d flag %s is missing from the app argv %s", fl, strings.Join(c.Engine.Argv, " "))
			}
		}
		if x.Overlay && !c.Overlay {
			add(x.ID, "the d.idle overlay is off")
		}
	}
	for _, x := range f.Off {
		for _, k := range sortedKeys(x.Knobs) {
			got, ok := c.Knobs[k]
			switch {
			case !ok:
				add(x.ID, "off knob %s does not exist", k)
			case got.Value != x.Knobs[k]:
				add(x.ID, "must stay off (%s) but knob %s is %v, expected %v", x.Reason, k, got.Value, x.Knobs[k])
			}
		}
		for _, fl := range x.FlagsAbsent {
			if slices.Contains(c.Engine.Argv, fl) {
				add(x.ID, "must stay off (%s) but the app argv carries %s", x.Reason, fl)
			}
		}
	}
	for _, fl := range f.NeverFlags {
		if slices.Contains(c.Engine.Argv, fl) {
			bad = append(bad, fmt.Sprintf("the app argv carries %s, which is never shipped", fl))
		}
	}
	return bad
}

// CheckCaps compares the capabilities the features need with those the engine listed (`caps`, one name per element). It
// fails closed: an empty have list is an error, not a pass.
func (f Features) CheckCaps(have []string) []string {
	if len(have) == 0 {
		return []string{"the engine listed no capabilities: cannot confirm any feature (fail closed)"}
	}
	var bad []string
	for _, x := range f.Features {
		for _, c := range x.Caps {
			if !slices.Contains(have, c) {
				bad = append(bad, fmt.Sprintf("feature %q: the engine does not list capability %s", x.ID, c))
			}
		}
	}
	return bad
}

func sortedKeys(m map[string]float64) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
