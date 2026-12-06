package combat

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"d2lod-bot/internal/d2"
)

// OpenerRow is one row of classdata/staticboss.json (card staticboss): the parameters of the Static Field opener for
// a class, optionally one build and one boss. A field left out keeps today's value (the combat.static* knobs and the
// skill's own range), so a file without rows plays exactly as before. The rule is data: no class or boss name here.
type OpenerRow struct {
	Class string `json:"class"`           // profile class, lower case ("sorceress")
	Build string `json:"build,omitempty"` // profile build; empty matches every build of the class
	Boss  string `json:"boss,omitempty"`  // monster key ("andariel"); empty matches every elite or boss
	// Casts is the number of casts that open one fight (combat.staticCasts); 0 switches the opener off for the row.
	Casts *int `json:"casts,omitempty"`
	// StopLifePct is the target life percent at or under which no more casts are made, per difficulty
	// ("normal", "nightmare", "hell"; combat.staticFloorNorm/NM/Hell).
	StopLifePct map[string]int `json:"stopLifePct,omitempty"`
	// Range is the distance in subtiles at or under which the cast is made (the skill's own range when absent).
	Range *int `json:"range,omitempty"`
}

var openerDifficulty = map[string]d2.Difficulty{"normal": d2.Normal, "nightmare": d2.Nightmare, "hell": d2.Hell}

// parseOpenerRows reads and checks the file; a class that no profile has, an unknown difficulty or a negative number is
// an error that names it (no silent fallback to another class).
func parseOpenerRows(b []byte, profiles []Profile) ([]OpenerRow, error) {
	var f struct {
		Rows []OpenerRow `json:"rows"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	classes := map[string]bool{}
	for _, p := range profiles {
		classes[strings.ToLower(p.Class)] = true
	}
	for i, r := range f.Rows {
		if !classes[r.Class] {
			return nil, fmt.Errorf("staticboss row %d: no combat profile for class %q", i, r.Class)
		}
		if r.Casts != nil && *r.Casts < 0 {
			return nil, fmt.Errorf("staticboss row %d (%s): casts %d is negative", i, r.Class, *r.Casts)
		}
		if r.Range != nil && *r.Range < 0 {
			return nil, fmt.Errorf("staticboss row %d (%s): range %d is negative", i, r.Class, *r.Range)
		}
		for k, v := range r.StopLifePct {
			if _, ok := openerDifficulty[k]; !ok {
				return nil, fmt.Errorf("staticboss row %d (%s): unknown difficulty %q (normal, nightmare, hell)", i, r.Class, k)
			}
			if v < 0 || v > 100 {
				return nil, fmt.Errorf("staticboss row %d (%s): stop life percent %d for %s is out of 0..100", i, r.Class, v, k)
			}
		}
	}
	return f.Rows, nil
}

var (
	openerOnce sync.Once
	openerRows []OpenerRow
)

func loadOpenerRows() []OpenerRow {
	openerOnce.Do(func() {
		if openerRows != nil {
			return
		}
		b, err := classFS.ReadFile("classdata/staticboss.json")
		if err == nil {
			openerRows, err = parseOpenerRows(b, loadClassData().profiles)
		}
		if err != nil {
			panic("combat: classdata/staticboss.json: " + err.Error())
		}
	})
	return openerRows
}

// openerRow is the most specific row for this profile and boss (build and boss each add one), nil when none applies.
func openerRow(pr *Profile, boss string) *OpenerRow {
	var best *OpenerRow
	bestScore := -1
	rows := loadOpenerRows()
	for i := range rows {
		r := &rows[i]
		if r.Class != strings.ToLower(pr.Class) || (r.Build != "" && r.Build != pr.Build) || (r.Boss != "" && r.Boss != boss) {
			continue
		}
		score := 0
		if r.Build != "" {
			score++
		}
		if r.Boss != "" {
			score++
		}
		if score > bestScore {
			best, bestScore = r, score
		}
	}
	return best
}
