// Package thresholds resolves, for one hero (class, build, mode, difficulty), the threshold of each decision of the
// decision-tree review (2027-01-02, decisions M1..M7) and names the layer that won. It is the one place that answers
// "what number runs, and why": the committed golden (testdata/dt-golden.txt) and `effcfg --resolved` print its cells.
//
// It owns no value. Every cell is produced by the function the bot calls (combat.ResolveDrink, town.SupplyPolicy,
// plandata.ActGateFor, the safety rule's ForMode) and is then explained by an independent chain of layers read from the
// data; a cell whose chain does not reproduce the produced value is an error (an unexplained cell), never a guess.
package thresholds

import (
	"fmt"
	"strings"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Layer names. A cell's winner is the last layer in its chain that sets the value.
const (
	LDefault   = "default"       // the code default of the knob (env.Default*)
	LKnob      = "knob"          // a tuning layer changed the knob (dashboard, config, scenario row, preset)
	LProfile   = "profile"       // the combat profile row of the class and build
	LHardcore  = "hardcore"      // the profile's modes.hardcore overlay
	LClassRow  = "class-row"     // a class row of a data table
	LArchetype = "archetype-row" // the archetype (family) row of a data table
	LNoRow     = "no-row"        // the data has no row for this hero (the cell prints "-")
)

// Hero is what the resolver answers for.
type Hero struct {
	Class    d2.Class
	Build    combat.Build // "" = the class default profile
	Hardcore bool
	Diff     d2.Difficulty
}

// Mode is "softcore" or "hardcore".
func (h Hero) Mode() string {
	if h.Hardcore {
		return "hardcore"
	}
	return "softcore"
}

// Cell is one resolved threshold.
type Cell struct {
	Decision string   // M1..M7 of the review
	Key      string   // the knob key, or the data field for a value without a knob
	Value    string   // "-" when the data has no row
	Layer    string   // the winning layer; with a knob source given, "knob(<source>)"
	Set      []string // every layer that set a value, lowest first
}

// Multi reports whether more than one layer above the default set the value.
func (c Cell) Multi() bool { return len(c.nonDefault()) > 1 }

// Overridden reports whether a layer above the default won.
func (c Cell) Overridden() bool { return len(c.nonDefault()) > 0 }

func (c Cell) nonDefault() []string {
	var out []string
	for _, l := range c.Set {
		if l != LDefault && l != LNoRow {
			out = append(out, l)
		}
	}
	return out
}

// Chain renders the set layers: "default>profile>hardcore".
func (c Cell) Chain() string { return strings.Join(c.Set, ">") }

// KnobSource says which tuning layer set a knob ("" or "default" = none did). It may be nil.
type KnobSource func(key string) string

type step struct {
	layer string
	v     int
	set   bool
}

// chain returns the cell of an int threshold: the winner is the last set step. It is an error when the winner's value is
// not the produced value (the cell is unexplained).
func chain(decision, key string, produced int, steps ...step) (Cell, error) {
	c := Cell{Decision: decision, Key: key, Value: fmt.Sprint(produced)}
	win := -1
	for i, s := range steps {
		if s.set {
			c.Set = append(c.Set, s.layer)
			win = i
		}
	}
	if win < 0 {
		return c, fmt.Errorf("thresholds: %s %s: no layer sets a value (unexplained)", decision, key)
	}
	if steps[win].v != produced {
		return c, fmt.Errorf("thresholds: %s %s: produced %d but the chain (%s) says %d from %s (unexplained)", decision, key, produced, c.Chain(), steps[win].v, steps[win].layer)
	}
	c.Layer = steps[win].layer
	return c, nil
}

// knobSteps are the two lowest layers of every knob: the code default, and a tuning override when the value differs.
func knobSteps(def, got int) []step {
	return []step{{LDefault, def, true}, {LKnob, got, got != def}}
}

func (c *Cell) annotate(src KnobSource) {
	if src != nil && c.Layer == LKnob {
		if s := src(c.Key); s != "" && s != "default" {
			c.Layer = "knob(" + s + ")"
		}
	}
}

// Resolve returns every cell for the hero over the tuning t, in a fixed order. src may be nil. An unknown class or
// build, a missing data table or an unexplained cell is an error that names it; nothing falls back to another class.
func Resolve(h Hero, t env.Tuning, src KnobSource) ([]Cell, error) {
	pr, err := combat.LookupProfile(h.Class, h.Build)
	if err != nil {
		return nil, err
	}
	def := env.DefaultTuning()
	var out []Cell
	for _, f := range []func(Hero, *combat.Profile, env.Tuning, env.Tuning) ([]Cell, error){
		survival, supply, merc, gear, bossStart, build,
	} {
		cs, err := f(h, pr, t, def)
		if err != nil {
			return nil, err
		}
		out = append(out, cs...)
	}
	for i := range out {
		out[i].annotate(src)
	}
	return out, nil
}
