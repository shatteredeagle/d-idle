// Package splits is the quest-triggered run split table and its tracker (docs/splits.md). A split is a quest that reads
// done; the table is data (splits.json), nothing here names a quest, a class or a build.
package splits

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed splits.json
var tableJSON []byte

// Def is one split of the table.
type Def struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Quest    string `json:"quest"`
	Optional bool   `json:"optional,omitempty"`
	// When makes a state split: it fires when the condition first holds, not when a quest turns done (Quest then only
	// labels the line and may repeat the quest of another split).
	When *When `json:"when,omitempty"`
	Act  int   `json:"-"`
}

// When is the condition of a state split. After must read done, Before must not, the character must be at MinClvl or
// more, and when Area is set the character must stand in that area id.
type When struct {
	After   string `json:"after"`
	Before  string `json:"before"`
	MinClvl int    `json:"min_clvl"`
	Area    int    `json:"area,omitempty"`
}

func (w When) holds(done map[string]bool, c Counters) bool {
	return done[w.After] && !done[w.Before] && c.Clvl >= w.MinClvl && (w.Area == 0 || c.Area == w.Area)
}

// Table is the ordered split list over all acts.
type Table struct {
	Defs []Def
}

type fileAct struct {
	Act    int   `json:"act"`
	Splits []Def `json:"splits"`
}

type file struct {
	Schema string    `json:"schema"`
	Note   string    `json:"note"`
	Acts   []fileAct `json:"acts"`
}

// Default is the embedded table.
func Default() (Table, error) { return Parse(tableJSON) }

// Parse reads and validates a table: unknown keys, duplicate ids or quests, and empty fields are errors.
func Parse(b []byte) (Table, error) {
	var f file
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return Table{}, fmt.Errorf("splits table: %w", err)
	}
	if f.Schema != "didle.splits/1" {
		return Table{}, fmt.Errorf("splits table: schema %q, want didle.splits/1", f.Schema)
	}
	ids, quests := map[string]bool{}, map[string]bool{}
	var t Table
	for _, a := range f.Acts {
		for _, d := range a.Splits {
			if d.ID == "" || d.Quest == "" || d.Title == "" {
				return Table{}, fmt.Errorf("splits table: act %d: id, title and quest are required (%+v)", a.Act, d)
			}
			if d.When != nil && (d.When.After == "" || d.When.Before == "") {
				return Table{}, fmt.Errorf("splits table: split %q: when needs after and before", d.ID)
			}
			if ids[d.ID] || (d.When == nil && quests[d.Quest]) {
				return Table{}, fmt.Errorf("splits table: duplicate id %q or quest %q", d.ID, d.Quest)
			}
			ids[d.ID] = true
			if d.When == nil {
				quests[d.Quest] = true
			}
			d.Act = a.Act
			t.Defs = append(t.Defs, d)
		}
	}
	return t, nil
}

// ByID returns the index of the split with this id, or -1.
func (t Table) ByID(id string) int {
	for i, d := range t.Defs {
		if d.ID == id {
			return i
		}
	}
	return -1
}

// Counters are the character and run totals at one moment. Min is game minutes (one per bot `minute` line, the unit of
// the act segments); Kills is the lifetime total on the character, KillsGame the total since the process started.
type Counters struct {
	Min       int `json:"min"`
	Clvl      int `json:"clvl"`
	Kills     int `json:"kills"`
	KillsGame int `json:"killsGame"`
	Deaths    int `json:"deaths"`
	Potions   int `json:"potionsUsed"`
	Gold      int `json:"gold"` // carried plus stash
	Restarts  int `json:"restarts"`
	// Area is the area id the character stands in; only a state split reads it, so it is not logged.
	Area int `json:"-"`
}

// Split is one fired split: the totals at the moment and the change since the previous split of the same difficulty.
type Split struct {
	ID    string `json:"id"`
	Quest string `json:"quest"`
	Act   int    `json:"act"`
	Diff  int    `json:"diff"`
	// Pre: the quest was already done when the quest reader was first polled (an earned save or a restart), so the time is
	// not this run's; deltas are zero and it never moves the previous-split mark.
	Pre bool `json:"pre"`
	// Saved: the bot had d2d write the character file right after the split (control verb save), so the files hold the
	// split state and a snapshot needs no lag. False when the verb was off, unavailable or failed.
	Saved bool `json:"saved"`
	Counters
	DMin, DKills, DDeaths, DPotions, DRestarts int
}

// Tracker fires splits once per difficulty, in table order, from a set of done quests. Not safe for concurrent use.
type Tracker struct {
	t     Table
	min   int
	fired map[string]bool // "diff/id"
	prev  map[int]Counters
}

// NewTracker returns a tracker over t.
func NewTracker(t Table) *Tracker {
	return &Tracker{t: t, fired: map[string]bool{}, prev: map[int]Counters{}}
}

// Tick counts one game minute (call from the minute line) and returns the count.
func (k *Tracker) Tick() int { k.min++; return k.min }

// Min is the game minutes counted so far.
func (k *Tracker) Min() int { return k.min }

// Poll fires the splits whose quest is in done (quest id set) and that have not fired for this difficulty. c.Min is
// overwritten with the tracker's minute count. pre marks the first poll of a reader (see Split.Pre).
func (k *Tracker) Poll(diff int, done map[string]bool, c Counters, pre bool) []Split {
	c.Min = k.min
	var out []Split
	for _, d := range k.t.Defs {
		key := fmt.Sprintf("%d/%s", diff, d.ID)
		if k.fired[key] {
			continue
		}
		if d.When != nil {
			if !d.When.holds(done, c) {
				continue
			}
		} else if !done[d.Quest] {
			continue
		}
		k.fired[key] = true
		s := Split{ID: d.ID, Quest: d.Quest, Act: d.Act, Diff: diff, Pre: pre, Counters: c}
		if !pre {
			p := k.prev[diff]
			s.DMin, s.DKills, s.DDeaths, s.DPotions, s.DRestarts = c.Min-p.Min, c.Kills-p.Kills, c.Deaths-p.Deaths, c.Potions-p.Potions, c.Restarts-p.Restarts
			k.prev[diff] = c
		}
		out = append(out, s)
	}
	return out
}

// KV is the log attributes of a split line (msg "split"); docs/splits.md is the format.
func (s Split) KV() []any {
	return []any{"id", s.ID, "quest", s.Quest, "act", s.Act, "diff", s.Diff, "pre", s.Pre, "saved", s.Saved, "min", s.Min, "dmin", s.DMin,
		"clvl", s.Clvl, "kills", s.Kills, "killsGame", s.KillsGame, "dkills", s.DKills, "deaths", s.Deaths, "ddeaths", s.DDeaths,
		"potionsUsed", s.Potions, "dpotions", s.DPotions, "gold", s.Gold, "restarts", s.Restarts, "drestarts", s.DRestarts}
}
