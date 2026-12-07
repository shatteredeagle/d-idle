package boss

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// Lines are the per-script safety lines (ADR 0035: a variable is data, never a literal in a script). They live in
// scriptlines.json keyed by Script.Name; the zero value of a field means "off" or "none", as on Script.
type Lines struct {
	EscapePct       int `json:"escapePct"`
	ChickenPct      int `json:"chickenPct"`
	DrinkPct        int `json:"drinkPct"`
	RetreatPct      int `json:"retreatPct"`
	MaxRetreats     int `json:"maxRetreats"`
	MinPotions      int `json:"minPotions"`
	RouteMinLifePct int `json:"routeMinLifePct"`
}

//go:embed scriptlines.json
var scriptLinesJSON []byte

var (
	linesOnce sync.Once
	linesRows map[string]Lines
	linesErr  error
)

// ScriptLines returns the row of one script name. An unknown name is an error, never a default.
func ScriptLines(name string) (Lines, error) {
	linesOnce.Do(func() {
		var f struct {
			Note    string           `json:"_note"`
			Scripts map[string]Lines `json:"scripts"`
		}
		d := json.NewDecoder(bytes.NewReader(scriptLinesJSON))
		d.DisallowUnknownFields()
		if err := d.Decode(&f); err != nil {
			linesErr = fmt.Errorf("boss: scriptlines.json: %w", err)
			return
		}
		linesRows = f.Scripts
	})
	if linesErr != nil {
		return Lines{}, linesErr
	}
	l, ok := linesRows[name]
	if !ok {
		return Lines{}, fmt.Errorf("boss: scriptlines.json has no row for script %q", name)
	}
	return l, nil
}

// withLines fills the safety lines of a script from its data row. The rows are embedded and checked by the tests, so a
// missing or broken row is a programming error and panics at construction, naming the script.
func withLines(s *Script) *Script {
	l, err := ScriptLines(s.Name)
	if err != nil {
		panic(err)
	}
	s.EscapePct, s.ChickenPct, s.DrinkPct = l.EscapePct, l.ChickenPct, l.DrinkPct
	s.RetreatPct, s.MaxRetreats, s.MinPotions = l.RetreatPct, l.MaxRetreats, l.MinPotions
	s.RouteMinLifePct = l.RouteMinLifePct
	return s
}
