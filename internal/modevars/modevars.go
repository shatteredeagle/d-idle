// Package modevars loads the mode overlay (ADR 0035): per-mode VALUES for existing tuning knobs, as data.
// Softcore has no file (the knob default is its row). The overlay never adds a code path; the bot applies the
// resolved values once, between the profile and the explicit overrides (bot.Config.BuildTuningWith).
package modevars

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"d2lod-bot/internal/env"
)

// Row is one overridden knob value with its provenance.
type Row struct {
	Value  float64 `json:"value"`
	Tag    string  `json:"tag"`    // V, S or U (docs/modevars.md)
	Source string  `json:"source"` // where the number comes from
}

// Overlay is the parsed file for one mode.
type Overlay struct {
	Mode  string         `json:"mode"`
	Knobs map[string]Row `json:"knobs"`
	// Classes holds per-class rows (lowercase class name as in classdata) merged over Knobs for that class.
	Classes map[string]map[string]Row `json:"classes,omitempty"`
}

// Parse reads and validates an overlay. classes are the known lowercase class names; wantMode is the mode the
// file must declare. Unknown fields, knob keys, classes, out-of-range values and rows without a tag or source are
// errors that name the offender.
func Parse(data []byte, wantMode string, classes []string) (*Overlay, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var o Overlay
	if err := dec.Decode(&o); err != nil {
		return nil, fmt.Errorf("modevars: %w", err)
	}
	if o.Mode != wantMode {
		return nil, fmt.Errorf("modevars: file mode %q, want %q", o.Mode, wantMode)
	}
	byKey := map[string]env.Knob{}
	for _, k := range env.Knobs() {
		byKey[k.Key] = k
	}
	known := map[string]bool{}
	for _, c := range classes {
		known[c] = true
	}
	check := func(where string, rows map[string]Row) error {
		for _, key := range sortedKeys(rows) {
			r := rows[key]
			k, ok := byKey[key]
			if !ok {
				return fmt.Errorf("modevars: %s: unknown knob %q", where, key)
			}
			if r.Value < k.Min || r.Value > k.Max {
				return fmt.Errorf("modevars: %s: knob %q value %v outside range %v..%v", where, key, r.Value, k.Min, k.Max)
			}
			if r.Tag != "V" && r.Tag != "S" && r.Tag != "U" {
				return fmt.Errorf("modevars: %s: knob %q tag %q, want V, S or U", where, key, r.Tag)
			}
			if strings.TrimSpace(r.Source) == "" {
				return fmt.Errorf("modevars: %s: knob %q has no source", where, key)
			}
		}
		return nil
	}
	if err := check("knobs", o.Knobs); err != nil {
		return nil, err
	}
	cn := make([]string, 0, len(o.Classes))
	for c := range o.Classes {
		cn = append(cn, c)
	}
	sort.Strings(cn)
	for _, c := range cn {
		if !known[c] {
			return nil, fmt.Errorf("modevars: unknown class %q", c)
		}
		if err := check("class "+c, o.Classes[c]); err != nil {
			return nil, err
		}
	}
	return &o, nil
}

// Load reads and validates a file.
func Load(path, wantMode string, classes []string) (*Overlay, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("modevars: %w", err)
	}
	o, err := Parse(b, wantMode, classes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return o, nil
}

// Values is the knob map for a class (lowercase name; "" = no class rows): the shared rows with the class rows
// merged over them. The result is ready for bot.ApplyOverrides.
func (o *Overlay) Values(class string) map[string]float64 {
	out := map[string]float64{}
	if o == nil {
		return out
	}
	for k, r := range o.Knobs {
		out[k] = r.Value
	}
	for k, r := range o.Classes[class] {
		out[k] = r.Value
	}
	return out
}

// Summary is the one-line start log text, e.g. "mode hardcore: 9 rows".
func (o *Overlay) Summary(class string) string {
	if o == nil {
		return "mode softcore: 0 rows"
	}
	return fmt.Sprintf("mode %s: %d rows", o.Mode, len(o.Values(class)))
}

// Describe lists the applied rows as "key=value" in key order, for the start log line.
func (o *Overlay) Describe(class string) string {
	vals := o.Values(class)
	keys := make([]string, 0, len(vals))
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%v", k, vals[k])
	}
	return strings.Join(parts, " ")
}

func sortedKeys(m map[string]Row) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}
