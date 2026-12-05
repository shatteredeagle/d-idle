// Package sweep is the data and the pure logic of the standing route sweeps (card sweepnight, owner decision 2026-12-04,
// docs/process/route-sweeps.md): the coverage matrix of every Act 1 and 2 quest and area, the segment definitions (start
// state, goal, budget), the generator of Proving Ground scenario rows from a segment, the classifier of a finished run and
// the trend and report writers. Nothing here starts a game: cmd/d2scenario sweep runs the rows through `d2scenario run`.
package sweep

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	sweepsdata "d2lod-bot/data/sweeps"
)

// Schema names of the two data files.
const (
	CoverageSchema = "didle.sweeps.coverage/1"
	SegmentsSchema = "didle.sweeps.segments/1"
)

// Evidence tags: V seen in a walked lab run, S a drill or offline test only, U none.
const (
	EvV = "V"
	EvS = "S"
	EvU = "U"
)

// CovQuest is one quest of the coverage matrix (Normal).
type CovQuest struct {
	ID           string   `json:"id"`   // quest board id (data/questboard)
	Task         string   `json:"task"` // task-layer id (the `Quest done:` log line); empty: none yet
	Act          int      `json:"act"`
	Word         int      `json:"word"` // index in the per-difficulty quest block (internal/saves questTable)
	Giver        string   `json:"giver"`
	Areas        []int    `json:"areas"` // the areas the route touches
	Start        string   `json:"start"` // board_auto, board_or_tap or player_tap
	Steps        []string `json:"steps"`
	Waypoint     int      `json:"waypoint"` // the area id of the waypoint the route expects (0: none)
	Hold         string   `json:"hold"`     // reward and item hold rules
	Evidence     string   `json:"evidence"`
	EvidenceNote string   `json:"evidence_note"`
}

// CovArea is one area of the coverage matrix.
type CovArea struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Act         int      `json:"act"`
	Town        bool     `json:"town"`
	LogName     string   `json:"log_name"` // what the bot's `Entered <name>` line says
	Waypoint    bool     `json:"waypoint"`
	Roles       []string `json:"roles"`
	Evidence    string   `json:"evidence"`
	EnteredLogs int      `json:"entered_logs"`
	Note        string   `json:"note,omitempty"`
}

// Coverage is coverage.json.
type Coverage struct {
	Schema     string            `json:"schema"`
	Difficulty string            `json:"difficulty"`
	Tags       map[string]string `json:"tags"`
	Quests     []CovQuest        `json:"quests"`
	Areas      []CovArea         `json:"areas"`
}

// Quest returns the quest with this board id.
func (c *Coverage) Quest(id string) (CovQuest, bool) {
	for _, q := range c.Quests {
		if q.ID == id {
			return q, true
		}
	}
	return CovQuest{}, false
}

// Area returns the area with this id.
func (c *Coverage) Area(id int) (CovArea, bool) {
	for _, a := range c.Areas {
		if a.ID == id {
			return a, true
		}
	}
	return CovArea{}, false
}

// LevelSpec is a hero level per class: a number (every class) or {"default": n, "sorceress": m} (lower case class names).
type LevelSpec map[string]int

// UnmarshalJSON accepts a bare number as the default.
func (l *LevelSpec) UnmarshalJSON(b []byte) error {
	var n int
	if err := json.Unmarshal(b, &n); err == nil {
		*l = LevelSpec{"default": n}
		return nil
	}
	m := map[string]int{}
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("level: want a number or a map of class to number: %w", err)
	}
	*l = m
	return nil
}

// For is the level of a class (lower case key, else default).
func (l LevelSpec) For(class string) (int, error) {
	if n, ok := l[strings.ToLower(class)]; ok {
		return n, nil
	}
	if n, ok := l["default"]; ok {
		return n, nil
	}
	return 0, fmt.Errorf("no level for class %q and no default", class)
}

// Goal is what ends a segment green.
type Goal struct {
	Kind  string `json:"kind"` // quest_done, area_reached, boss_killed or item_held
	Quest string `json:"quest,omitempty"`
	Boss  string `json:"boss,omitempty"`
	Code  string `json:"code,omitempty"`
	Area  int    `json:"area,omitempty"`
}

// Start is the hero's state at the start of a segment.
type Start struct {
	Mode       string    `json:"mode"` // town or field
	Area       int       `json:"area"` // field only
	Level      LevelSpec `json:"level"`
	Gold       int       `json:"gold"`
	QuestsDone []string  `json:"quests_done"`
	Waypoints  []int     `json:"waypoints"` // area ids
}

// Budget is the virtual-minute budget; wall minutes are a VOID cap only.
type Budget struct {
	VirtualMin float64 `json:"virtual_min"`
	WallMin    int     `json:"wall_min"`
}

// Segment is one swept stretch of the route.
type Segment struct {
	ID             string   `json:"id"`
	Act            int      `json:"act"`
	Title          string   `json:"title"`
	Quest          string   `json:"quest"`
	Goal           Goal     `json:"goal"`
	Start          Start    `json:"start"`
	StartBy        string   `json:"start_by"` // tap (a player tap on the board) or auto (the board starts it)
	Taps           []string `json:"taps"`
	Chunks         []string `json:"chunks"`
	Budget         Budget   `json:"budget"`
	Acts           []int    `json:"acts"`
	FailureClasses []string `json:"failure_classes"`
	Status         string   `json:"status"` // supported or unsupported
	Reason         string   `json:"reason,omitempty"`
	Note           string   `json:"note,omitempty"`
	StopSplit      string   `json:"stop_split,omitempty"` // the split (internal/splits) whose line ends the run: D2SCEN_STOP_AFTER_SPLIT for a runner that has no goal watcher
	Tier           bool     `json:"tier"`                 // wear the fixed gear tier of the hero level (data/gearTiers)
}

// Segments is segments.json.
type Segments struct {
	Schema   string         `json:"schema"`
	Note     string         `json:"note"`
	Classes  []string       `json:"classes"`
	Tiers    map[string]int `json:"tiers"` // tier name to the hero level it is made for
	Segments []Segment      `json:"segments"`
}

// Get returns the segment with this id.
func (s *Segments) Get(id string) (Segment, bool) {
	for _, g := range s.Segments {
		if g.ID == id {
			return g, true
		}
	}
	return Segment{}, false
}

// TierFor is the highest tier whose level the hero has reached ("" when none: a fresh hero keeps its starter kit).
func (s *Segments) TierFor(level int) string {
	best, bl := "", 0
	names := make([]string, 0, len(s.Tiers))
	for n := range s.Tiers {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if l := s.Tiers[n]; l <= level && l > bl {
			best, bl = n, l
		}
	}
	return best
}

func strict(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// ParseCoverage reads coverage.json (strict).
func ParseCoverage(b []byte) (*Coverage, error) {
	var c Coverage
	if err := strict(b, &c); err != nil {
		return nil, fmt.Errorf("coverage: %w", err)
	}
	if c.Schema != CoverageSchema {
		return nil, fmt.Errorf("coverage: schema %q, want %q", c.Schema, CoverageSchema)
	}
	return &c, nil
}

// ParseSegments reads segments.json (strict).
func ParseSegments(b []byte) (*Segments, error) {
	var s Segments
	if err := strict(b, &s); err != nil {
		return nil, fmt.Errorf("segments: %w", err)
	}
	if s.Schema != SegmentsSchema {
		return nil, fmt.Errorf("segments: schema %q, want %q", s.Schema, SegmentsSchema)
	}
	return &s, nil
}

// Load reads the embedded data.
func Load() (*Coverage, *Segments, error) {
	c, err := ParseCoverage(sweepsdata.Coverage)
	if err != nil {
		return nil, nil, err
	}
	s, err := ParseSegments(sweepsdata.Segments)
	if err != nil {
		return nil, nil, err
	}
	return c, s, nil
}

// Select returns the segments whose id equals one of the ids or starts with one that ends in '.' ("a1." takes all of Act 1);
// an empty list takes every supported segment. act 0 is any act.
func (s *Segments) Select(ids []string, act int) []Segment {
	var out []Segment
	for _, g := range s.Segments {
		if act != 0 && g.Act != act {
			continue
		}
		if len(ids) == 0 {
			if g.Status == "supported" {
				out = append(out, g)
			}
			continue
		}
		for _, id := range ids {
			if g.ID == id || (strings.HasSuffix(id, ".") && strings.HasPrefix(g.ID, id)) {
				out = append(out, g)
				break
			}
		}
	}
	return out
}
