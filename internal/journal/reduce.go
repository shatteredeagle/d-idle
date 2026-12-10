package journal

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/attempt"
)

// Flapping defaults of the report (the same numbers as the gate-flapping invariant row, docs/invariants.md).
const (
	FlapCount = 6
	FlapSecs  = 600
)

const (
	maxTimeline = 4000
	recentN     = 8
	tickMaxGap  = 10 * time.Second // a longer gap between two tick lines is a restart or a pause, not play time
)

// Item is one entry of the held-back timeline.
type Item struct {
	T      time.Time `json:"t"`
	Kind   string    `json:"kind"` // gate, park, run, hold, refusal, reward, safety, invariant, death, split, boss
	Key    string    `json:"key,omitempty"`
	Text   string    `json:"text"`
	Before []string  `json:"before,omitempty"` // the decisions that led here (parks)
}

// Hold is a standing reason the hero or the board is held back.
type Hold struct {
	Kind   string    `json:"kind"`
	Key    string    `json:"key"`
	Detail string    `json:"detail"`
	Since  time.Time `json:"since"`
	Count  int       `json:"count,omitempty"`
}

// Profile is where the game time, the parks, the town trips and the deaths went.
type Profile struct {
	Source    string           `json:"source"`           // "tick" (1 Hz lines), "minute" (one line a minute) or "" (neither seen)
	Millis    map[string]int64 `json:"millis"`           // game time per area
	Family    map[string]int64 `json:"family,omitempty"` // game time per chain family
	Parks     int              `json:"parks"`
	TownTrips int              `json:"townTrips"`
	Deaths    int              `json:"deaths"`
	Splits    int              `json:"splits"`
}

type gateTrack struct {
	met     bool
	short   string
	toggles []time.Time
	evals   int
}

type bossRun struct{ runs, killed int }

// Model is the state of a reduced log.
type Model struct {
	Lines    int       `json:"lines"`
	Journal  int       `json:"journalLines"` // journal lines seen; 0 means degraded mode
	First    time.Time `json:"first"`
	Last     time.Time `json:"last"`
	Area     string    `json:"area,omitempty"`
	Family   string    `json:"family,omitempty"`
	Goal     string    `json:"goal,omitempty"`
	Step     string    `json:"step,omitempty"`
	Clvl     int       `json:"clvl,omitempty"`
	Decision string    `json:"decision,omitempty"` // the last decision: code and params
	Holds    map[string]*Hold
	Runs     map[string]string `json:"runs,omitempty"` // quest/chunk -> status[:code]
	Timeline []Item            `json:"timeline"`
	Prof     Profile           `json:"profile"`
	// Attempts are the boss attempts the log shows, each with its class (internal/attempt); Stalls counts `journal ev=stall`.
	Attempts []Attempt `json:"attempts,omitempty"`
	Stalls   int       `json:"stalls,omitempty"`

	gates     map[string]*gateTrack
	kills     map[string]int
	bossKills map[string]int
	pathKills map[string]map[string]int // boss -> path (board, leveler) -> boss kill lines that carry a path
	runAtt    []Attempt                 // attempts read from `boss run` lines (used when no `journal ev=attempt` line exists)
	evAtt     []Attempt                 // attempts read from `journal ev=attempt` lines
	bosses    map[string]*bossRun
	invs      map[string]int
	lastVT    time.Time
	wallLast  time.Time
	haveVT    bool
	tickAt    time.Time
	minArea   map[string]int
	recent    []string
	hasTick   bool
	hasGate   bool
	hasStart  bool // a quest auto-start or board start line was seen
}

// NewModel is an empty model.
func NewModel() *Model {
	return &Model{Holds: map[string]*Hold{}, Runs: map[string]string{}, gates: map[string]*gateTrack{}, kills: map[string]int{}, bossKills: map[string]int{}, pathKills: map[string]map[string]int{},
		bosses: map[string]*bossRun{}, invs: map[string]int{}, minArea: map[string]int{},
		Prof: Profile{Millis: map[string]int64{}, Family: map[string]int64{}}}
}

// Degraded reports that the log carries no journal lines: only the older act gate, park and split lines were read.
func (m *Model) Degraded() bool { return m.Journal == 0 }

func (m *Model) stamp(l Line) time.Time {
	switch {
	case l.VT > 0:
		vt := time.UnixMilli(l.VT)
		if !m.haveVT && !m.wallLast.IsZero() {
			m.shift(vt.Sub(m.wallLast)) // the lines before the first game-time stamp ran on the wall clock: put them just before it
		}
		m.lastVT, m.haveVT = vt, true
		return vt
	case m.haveVT:
		return m.lastVT
	}
	if !l.Wall.IsZero() {
		m.wallLast = l.Wall
	}
	return l.Wall
}

// shift moves every stamp taken so far by d.
func (m *Model) shift(d time.Duration) {
	m.First, m.Last = m.First.Add(d), m.Last.Add(d)
	for i := range m.Timeline {
		m.Timeline[i].T = m.Timeline[i].T.Add(d)
	}
	for _, h := range m.Holds {
		h.Since = h.Since.Add(d)
	}
	for _, g := range m.gates {
		for i := range g.toggles {
			g.toggles[i] = g.toggles[i].Add(d)
		}
	}
}

func (m *Model) add(it Item) {
	if len(m.Timeline) >= maxTimeline {
		m.Timeline = append(m.Timeline[:0], m.Timeline[len(m.Timeline)/2:]...)
	}
	m.Timeline = append(m.Timeline, it)
}

func (m *Model) setHold(h Hold) {
	if old := m.Holds[h.Key]; old != nil && old.Detail == h.Detail {
		old.Count++
		return
	}
	h.Count = 1
	m.Holds[h.Key] = &h
}

func (m *Model) note(s string) {
	m.recent = append(m.recent, s)
	if len(m.recent) > recentN {
		m.recent = m.recent[1:]
	}
}

// Feed folds one parsed line into the model.
func (m *Model) Feed(l Line) {
	m.Lines++
	t := m.stamp(l)
	if m.First.IsZero() {
		m.First = t
	}
	if t.After(m.Last) {
		m.Last = t
	}
	switch {
	case l.Msg == Msg && (l.Get("ev") == EvEngage || l.Get("ev") == EvFight):
		// the fight trace (fights.go) reads these; they do not make the log "journal" for this report
	case l.Msg == Msg:
		m.Journal++
		m.journal(l, t)
	case l.Msg == "tick":
		m.tick(l, t)
	case l.Msg == "minute":
		m.minute(l)
	case strings.HasPrefix(l.Msg, "act gate met"):
		m.gate(t, l.Get("quest"), "")
	case strings.HasPrefix(l.Msg, "act gate unmet"):
		m.gate(t, l.Get("quest"), l.Get("short"))
	case l.Msg == "quest auto-start held back":
		if m.Journal == 0 { // a journal hold line already says it, with a code
			m.autoHold(t, "", l.Get("why"))
		}
	case strings.HasPrefix(l.Msg, "quest board: ") && strings.Contains(l.Msg, " parked: "):
		if m.Journal == 0 || m.Runs[parkKey(l.Msg)] != "parked" {
			m.parkLine(t, l.Msg)
		}
	case strings.HasPrefix(l.Msg, "quest board: starting chunk "), strings.Contains(l.Msg, "started by itself"):
		m.hasStart = true
		m.add(Item{T: t, Kind: "run", Text: strings.TrimPrefix(l.Msg, "quest board: ")})
	case strings.HasPrefix(l.Msg, "quest auto-start"):
		m.hasStart = true
		m.add(Item{T: t, Kind: "run", Text: l.Msg})
	case l.Msg == "boss run":
		m.bossLine(t, l)
	case l.Msg == "boss run cancelled from outside":
		m.add(Item{T: t, Kind: "safety", Text: "boss run of " + l.Get("boss") + " cancelled from outside (" + l.Get("cause") + ") after " + l.Get("ran")})
	case l.Msg == "combat kill":
		m.kills[strings.ToLower(l.Get("monster"))]++
		if l.Get("boss") == "true" {
			b := strings.ToLower(l.Get("monster"))
			m.bossKills[b]++
			if p := l.Get("path"); p != "" {
				if m.pathKills[b] == nil {
					m.pathKills[b] = map[string]int{}
				}
				m.pathKills[b][p]++
			}
		}
	case strings.HasPrefix(l.Msg, "invariant "):
		name := strings.TrimPrefix(l.Msg, "invariant ")
		m.invs[name]++
		m.add(Item{T: t, Kind: "invariant", Key: name, Text: name + " " + trunc(l.Get("detail"), 160)})
	case l.Msg == "death":
		m.Prof.Deaths++
		m.add(Item{T: t, Kind: "death", Text: "death in " + firstOf(l.Get("area"), m.Area), Before: m.recentCopy()})
	case l.Msg == "split":
		m.Prof.Splits++
		m.add(Item{T: t, Kind: "split", Text: "split " + firstOf(l.Get("id"), l.Get("quest"), l.Get("name"))})
	case l.Msg == "town trip":
		m.Prof.TownTrips++
	case strings.Contains(strings.ToLower(l.Msg), "reward") && strings.Contains(strings.ToLower(l.Msg), "hold"):
		m.add(Item{T: t, Kind: "reward", Text: l.Msg})
	case strings.HasPrefix(l.Msg, "quest board: hand-in"):
		m.add(Item{T: t, Kind: "reward", Text: strings.TrimPrefix(l.Msg, "quest board: ")})
	}
}

func firstOf(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func (m *Model) recentCopy() []string { return append([]string(nil), m.recent...) }

func parkKey(msg string) string {
	s := strings.TrimPrefix(msg, "quest board: ")
	if i := strings.Index(s, " parked: "); i >= 0 {
		return s[:i]
	}
	return s
}

func (m *Model) parkLine(t time.Time, msg string) {
	s := strings.TrimPrefix(msg, "quest board: ")
	i := strings.Index(s, " parked: ")
	key, why := s[:i], s[i+len(" parked: "):]
	m.Runs[key] = "parked"
	m.Prof.Parks++
	m.setHold(Hold{Kind: "park", Key: "park:" + key, Detail: why, Since: t})
	m.add(Item{T: t, Kind: "park", Key: key, Text: key + " parked: " + why, Before: m.recentCopy()})
}

func (m *Model) autoHold(t time.Time, code, why string) {
	if code == "" && why == "" {
		delete(m.Holds, "autohold")
		m.add(Item{T: t, Kind: "hold", Text: "auto-start hold cleared"})
		return
	}
	d := why
	if code != "" {
		d = code + ": " + why
	}
	if old := m.Holds["autohold"]; old != nil && old.Detail == d {
		return
	}
	m.setHold(Hold{Kind: "hold", Key: "autohold", Detail: d, Since: t})
	m.add(Item{T: t, Kind: "hold", Text: "auto-start held back: " + d})
}

func (m *Model) gate(t time.Time, quest, short string) {
	m.hasGate = true
	g := m.gates[quest]
	if g == nil {
		g = &gateTrack{met: true}
		m.gates[quest] = g
	}
	g.evals++
	met := short == ""
	if met == g.met && short == g.short && g.evals > 1 {
		return
	}
	if met != g.met || g.evals == 1 && !met {
		g.toggles = append(g.toggles, t)
	}
	g.met, g.short = met, short
	key := "gate:" + quest
	if met {
		delete(m.Holds, key)
		m.add(Item{T: t, Kind: "gate", Key: quest, Text: "gate met: " + quest})
		return
	}
	m.Holds[key] = &Hold{Kind: "gate", Key: key, Detail: short, Since: t, Count: 1}
	m.add(Item{T: t, Kind: "gate", Key: quest, Text: "gate unmet: " + quest + ": " + short})
}

// flaps counts the met/unmet toggles of quest inside the busiest FlapSecs window.
func (g *gateTrack) flaps() int {
	best := 0
	for i := range g.toggles {
		n := 0
		for j := i; j < len(g.toggles) && g.toggles[j].Sub(g.toggles[i]) <= FlapSecs*time.Second; j++ {
			n++
		}
		best = max(best, n)
	}
	return best
}

func (m *Model) bossLine(t time.Time, l Line) {
	b := strings.ToLower(l.Get("boss"))
	br := m.bosses[b]
	if br == nil {
		br = &bossRun{}
		m.bosses[b] = br
	}
	br.runs++
	m.runAtt = append(m.runAtt, attemptOfRun(t, l))
	if l.Get("killed") == "true" {
		br.killed++
	}
	txt := "boss run " + l.Get("boss") + " killed=" + l.Get("killed")
	if e := l.Get("err"); e != "" {
		txt += " err=" + e
	}
	if el := l.Get("elapsed"); el != "" {
		txt += " after " + el
	}
	m.add(Item{T: t, Kind: "boss", Key: b, Text: txt})
}

func (m *Model) tick(l Line, t time.Time) {
	area, fam := l.Get("area"), l.Get("chain")
	m.Area, m.hasTick = area, true
	if fam == "" {
		fam = "none"
	}
	m.Family = fam
	if !m.tickAt.IsZero() {
		if d := t.Sub(m.tickAt); d > 0 && d <= tickMaxGap {
			m.Prof.Millis[area] += d.Milliseconds()
			m.Prof.Family[fam] += d.Milliseconds()
		}
	}
	m.tickAt = t
	m.Prof.Source = "tick"
}

func (m *Model) minute(l Line) {
	m.minArea["area#"+l.Get("area")]++
	m.Goal, m.Step = l.Get("goal"), l.Get("step")
	if n := l.Int("clvl"); n > 0 {
		m.Clvl = n
	}
	if !m.hasTick {
		m.Prof.Source = "minute"
	}
}

func (m *Model) journal(l Line, t time.Time) {
	switch l.Get("ev") {
	case EvDecision:
		params := paramText(l)
		m.Decision = l.Get("code") + params
		if f := l.Get("family"); f != "" {
			m.Family = f
		}
		if a := l.Get("area"); a != "" {
			m.Area = a
		}
		m.note(l.Get("code") + params)
	case EvRefusal:
		key := "refusal:" + l.Get("what")
		if l.Get("act") == "clear" {
			delete(m.Holds, key)
			m.add(Item{T: t, Kind: "refusal", Key: key, Text: "refusal cleared: " + l.Get("what")})
			return
		}
		d := firstOf(l.Get("code"), "refused") + " needs " + l.Get("need")
		if w := l.Get("wake"); w != "" {
			d += " (ends when " + w + ")"
		}
		m.Holds[key] = &Hold{Kind: "refusal", Key: key, Detail: d, Since: t, Count: 1}
		m.add(Item{T: t, Kind: "refusal", Key: key, Text: l.Get("what") + ": " + d})
	case EvAttempt:
		m.evAtt = append(m.evAtt, Attempt{T: t, Boss: l.Get("boss"), Path: firstOf(l.Get("path"), attempt.PathBoard), Class: l.Get("class"), Cause: l.Get("cause"),
			Detail: l.Get("detail"), Killed: l.Get("killed") == "true", Why: l.Get("why")})
	case EvStall:
		m.Stalls++
		m.add(Item{T: t, Kind: "stall", Key: l.Get("quest") + "/" + l.Get("chunk"), Text: "no progress for " + l.Get("mins") + " min: " + l.Get("quest") + "/" + l.Get("chunk")})
	case EvRun:
		k := l.Get("quest") + "/" + l.Get("chunk")
		to := l.Get("to")
		if c := l.Get("code"); c != "" {
			to += ":" + c
		}
		m.Runs[k] = to
		it := Item{T: t, Kind: "run", Key: k, Text: k + " " + l.Get("from") + " -> " + to}
		if l.Get("to") == "parked" {
			m.Prof.Parks++
			it.Kind, it.Before = "park", m.recentCopy()
			m.Holds["park:"+k] = &Hold{Kind: "park", Key: "park:" + k, Detail: l.Get("code"), Since: t, Count: 1}
		} else {
			delete(m.Holds, "park:"+k)
		}
		if l.Get("to") == "finished" || l.Get("to") == "stopped" {
			delete(m.Runs, k)
		}
		m.add(it)
	case EvHold:
		m.autoHold(t, l.Get("code"), l.Get("why"))
	}
}

func paramText(l Line) string {
	var ks []string
	for k := range l.KV {
		if strings.HasPrefix(k, "p.") {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	var b strings.Builder
	for _, k := range ks {
		fmt.Fprintf(&b, " %s=%s", k[2:], l.KV[k])
	}
	return b.String()
}

// Finish settles the profile after the last line (the minute fallback) and orders the holds.
func (m *Model) Finish() {
	m.finishAttempts()
	if !m.hasTick {
		for a, n := range m.minArea {
			m.Prof.Millis[a] = int64(n) * 60000
		}
	}
}
