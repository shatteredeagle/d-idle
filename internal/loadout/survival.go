package loadout

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	loadoutdata "d2lod-bot/data/loadout"
)

// The Survival panel (card loadoutsurvival, wireframe v2): a dial Cautious / Balanced / Aggressive (the stance row of
// the policy sheet) and three sliders of five word stops, each over one stance knob. Words map to knob values in data
// (data/loadout/survival.json plus the stance row's class values); the page never shows a number.

// SurvivalSchema names the table, SurvivalChoiceSchema the per-hero file.
const (
	SurvivalSchema       = "didle.survival/1"
	SurvivalChoiceSchema = "didle.survivalchoice/1"
	DialCustom           = "custom"
	survivalStops        = 5
)

// SurvivalTable is survival.json.
type SurvivalTable struct {
	Schema  string            `json:"schema"`
	Note    string            `json:"note,omitempty"`
	Intro   string            `json:"intro"`
	Always  string            `json:"always"`
	Dials   []SurvivalDial    `json:"dials"`
	Custom  string            `json:"custom"`
	Sliders []SurvivalSlider  `json:"sliders"`
	Ends    []string          `json:"ends"`
	Read    map[string]string `json:"read"`
}

// SurvivalDial is one dial word: the stance row option it sets and the slider stop it stands for.
type SurvivalDial struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Stance string `json:"stance"`
	Stop   int    `json:"stop"`
}

// SurvivalSlider is one slider: its knob, five stop words (sooner first) and the values of the two end stops.
type SurvivalSlider struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Knob   string     `json:"knob"`
	Stops  []string   `json:"stops"`
	Sooner string     `json:"sooner"`
	Later  string     `json:"later"`
	Ends   [2]float64 `json:"ends"`
}

// SurvivalChoice is what a hero has picked: a dial word, or custom stops on top of a base dial (whose stance row
// option keeps the stance's other knobs).
type SurvivalChoice struct {
	Schema string `json:"schema"`
	Dial   string `json:"dial"`
	Base   string `json:"base"`
	Stops  []int  `json:"stops"`
}

// SurvivalError is a refused choice with a stable code.
type SurvivalError struct{ Code, Text string }

func (e *SurvivalError) Error() string { return "survival: " + e.Text }

// ParseSurvival decodes and validates the table strictly.
func ParseSurvival(b []byte) (*SurvivalTable, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var t SurvivalTable
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("loadout survival: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("loadout survival: trailing data after the object")
	}
	if t.Schema != SurvivalSchema {
		return nil, fmt.Errorf("loadout survival: schema %q, want %q", t.Schema, SurvivalSchema)
	}
	if len(t.Dials) != 3 || t.Custom == "" || len(t.Sliders) == 0 || len(t.Ends) != 2 {
		return nil, errors.New("loadout survival: needs three dial words, the custom word, sliders and the two end words")
	}
	for i, d := range t.Dials {
		if d.ID == "" || d.ID == DialCustom || d.Label == "" || d.Stance == "" || d.Stop != i+1 {
			return nil, fmt.Errorf("loadout survival: dial %q needs an id, a label, a stance and stop %d", d.ID, i+1)
		}
	}
	for _, s := range t.Sliders {
		if s.ID == "" || s.Title == "" || s.Knob == "" || len(s.Stops) != survivalStops || s.Sooner == "" || s.Later == "" {
			return nil, fmt.Errorf("loadout survival: slider %q needs an id, a title, a knob, %d stop words and both effects", s.ID, survivalStops)
		}
		for _, w := range append(slices.Clone(s.Stops), s.Title, s.Sooner, s.Later) {
			if strings.ContainsAny(w, "0123456789") {
				return nil, fmt.Errorf("loadout survival: slider %q: no number on the page (%q)", s.ID, w)
			}
		}
	}
	for _, k := range []string{"now", "new", "careful", "bolder", "mixed", "same"} {
		if t.Read[k] == "" {
			return nil, fmt.Errorf("loadout survival: read has no %q", k)
		}
	}
	return &t, nil
}

var (
	survivalOnce sync.Once
	survivalTbl  *SurvivalTable
	survivalErr  error
)

// ShippedSurvival is the embedded table (parsed once).
func ShippedSurvival() (*SurvivalTable, error) {
	survivalOnce.Do(func() { survivalTbl, survivalErr = ParseSurvival(loadoutdata.Survival) })
	return survivalTbl, survivalErr
}

// Dial returns the dial word with id.
func (t *SurvivalTable) Dial(id string) (SurvivalDial, bool) {
	i := slices.IndexFunc(t.Dials, func(d SurvivalDial) bool { return d.ID == id })
	if i < 0 {
		return SurvivalDial{}, false
	}
	return t.Dials[i], true
}

// DialOfStance is the dial word of a stance row option ("" none).
func (t *SurvivalTable) DialOfStance(stance string) string {
	for _, d := range t.Dials {
		if d.Stance == stance {
			return d.ID
		}
	}
	return ""
}

// ChoiceFor is the plain choice of a dial word: every slider on the dial's stop.
func (t *SurvivalTable) ChoiceFor(dial string) SurvivalChoice {
	d, _ := t.Dial(dial)
	st := make([]int, len(t.Sliders))
	for i := range st {
		st[i] = d.Stop
	}
	return SurvivalChoice{Schema: SurvivalChoiceSchema, Dial: dial, Base: dial, Stops: st}
}

// Check validates a choice and returns it settled: stops that equal a dial's stops read as that dial (the page's
// "back to a word"), any other stops read as custom on the given base.
func (t *SurvivalTable) Check(c SurvivalChoice) (SurvivalChoice, error) {
	bad := func(code, f string, a ...any) (SurvivalChoice, error) {
		return SurvivalChoice{}, &SurvivalError{Code: code, Text: fmt.Sprintf(f, a...)}
	}
	if c.Dial != DialCustom {
		if _, ok := t.Dial(c.Dial); !ok {
			return bad("dial", "%q is not a dial word", c.Dial)
		}
		if len(c.Stops) == 0 {
			return t.ChoiceFor(c.Dial), nil
		}
	}
	if len(c.Stops) != len(t.Sliders) {
		return bad("stops", "%d stops for %d sliders", len(c.Stops), len(t.Sliders))
	}
	for i, s := range c.Stops {
		if s < 0 || s >= survivalStops {
			return bad("stops", "slider %q has no stop %d", t.Sliders[i].ID, s)
		}
	}
	for _, d := range t.Dials {
		if slices.Equal(c.Stops, t.ChoiceFor(d.ID).Stops) {
			return t.ChoiceFor(d.ID), nil
		}
	}
	base := c.Base
	if base == "" || base == DialCustom {
		base = c.Dial
	}
	if _, ok := t.Dial(base); !ok {
		return bad("base", "a custom choice needs a dial word as its base, not %q", c.Base)
	}
	return SurvivalChoice{Schema: SurvivalChoiceSchema, Dial: DialCustom, Base: base, Stops: slices.Clone(c.Stops)}, nil
}

// StanceFunc is a stance row option's knob values for the hero's class (decide.PolicyOption.KnobsFor).
type StanceFunc func(option string) (map[string]float64, error)

// Values are the five knob values of slider i: the two ends from the table, the middle three from the stance row for
// the class (a stance without the knob uses the knob's default).
func (t *SurvivalTable) Values(i int, stance StanceFunc, defaults map[string]float64) ([survivalStops]float64, error) {
	var v [survivalStops]float64
	s := t.Sliders[i]
	v[0], v[survivalStops-1] = s.Ends[0], s.Ends[1]
	for _, d := range t.Dials {
		kv, err := stance(d.Stance)
		if err != nil {
			return v, err
		}
		x, ok := kv[s.Knob]
		if !ok {
			if x, ok = defaults[s.Knob]; !ok {
				return v, fmt.Errorf("loadout survival: no value for %s on %q and no default", s.Knob, d.Stance)
			}
		}
		v[d.Stop] = x
	}
	return v, nil
}

// Knobs maps a checked choice to knob values: slider knob -> value. The stance row option is the base dial's.
func (t *SurvivalTable) Knobs(c SurvivalChoice, stance StanceFunc, defaults map[string]float64) (map[string]float64, error) {
	out := map[string]float64{}
	for i, s := range t.Sliders {
		v, err := t.Values(i, stance, defaults)
		if err != nil {
			return nil, err
		}
		out[s.Knob] = v[c.Stops[i]]
	}
	return out, nil
}

// KnobEdits is Knobs as a tuner edit: a stop whose value is the knob's default (the Balanced stance sets nothing) is a
// reset (nil), so the hero's profile value rules as it does on Balanced today.
func (t *SurvivalTable) KnobEdits(c SurvivalChoice, stance StanceFunc, defaults map[string]float64) (map[string]*float64, error) {
	kv, err := t.Knobs(c, stance, defaults)
	if err != nil {
		return nil, err
	}
	out := map[string]*float64{}
	for i, s := range t.Sliders {
		v := kv[s.Knob]
		out[s.Knob] = &v
		for _, d := range t.Dials {
			if d.Stop != c.Stops[i] {
				continue
			}
			if sv, err := stance(d.Stance); err == nil {
				if _, set := sv[s.Knob]; !set {
					out[s.Knob] = nil
				}
			}
		}
	}
	return out, nil
}

// SurvivalStore is a hero's survival choice beside its loadout: survival-<hero>.json.
type SurvivalStore struct{ Path string }

// SurvivalStoreFor returns the store of hero in stateDir.
func SurvivalStoreFor(stateDir, hero string) (*SurvivalStore, error) {
	if _, err := StoreFor(stateDir, hero); err != nil {
		return nil, err
	}
	return &SurvivalStore{Path: filepath.Join(stateDir, "survival-"+hero+".json")}, nil
}

// Load reads the choice and its revision; no file is (nil, "", nil).
func (s *SurvivalStore) Load() (*SurvivalChoice, string, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var c SurvivalChoice
	if err := dec.Decode(&c); err != nil || c.Schema != SurvivalChoiceSchema {
		return nil, "", fmt.Errorf("survival: %s does not read as %s", s.Path, SurvivalChoiceSchema)
	}
	return &c, revOf(b), nil
}

// Save writes the choice atomically.
func (s *SurvivalStore) Save(c SurvivalChoice) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	return writeAtomic(s.Path, append(b, '\n'))
}

func revOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}
