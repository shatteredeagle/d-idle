package tracedetect

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Detector names, in report order.
const (
	DPotions = "potions_wasted"
	DBoss    = "boss_not_attacked"
	DNothing = "attacks_hit_nothing"
	DLoot    = "loot_left"
	DPhase   = "phase_time"
	DNested  = "nested_or_late"
	DPinned  = "pinned"
)

var order = []string{DPotions, DBoss, DNothing, DLoot, DPhase, DNested, DPinned}

// Config holds the thresholds; Default is what the report uses.
type Config struct {
	WasteLifePct int           // a potion drunk at or above this life percent is a waste
	BossIdle     time.Duration // a live boss in reach with no attack for this long
	BossReach    int           // "in reach": engage dist at most this (game units of the engage line)
	PinIdle      time.Duration // no attack with hostiles adjacent for this long
	PinDist      int           // "adjacent": engage dist at most this
	NestAllowed  int           // nesting up to this depth is by design (card nestfight: one fight may start from an approach walk's yield, depth 2); deeper is a finding
	NestWindow   time.Duration // fight records with 0 ticks within this window are one unwinding nested stack
}

func Default() Config {
	return Config{WasteLifePct: 70, BossIdle: 8 * time.Second, BossReach: 12, PinIdle: 5 * time.Second, PinDist: 3, NestAllowed: 2, NestWindow: time.Second}
}

// Finding is one flagged moment.
type Finding struct {
	Detector string    `json:"detector"`
	At       time.Time `json:"at"`
	Secs     float64   `json:"secs,omitempty"`
	Detail   string    `json:"detail"`
}

// Verdict is the per-detector count and one line.
type Verdict struct {
	Detector string  `json:"detector"`
	Count    int     `json:"count"`
	Secs     float64 `json:"secs,omitempty"`
	Line     string  `json:"line"`
}

// Phase is the time spent in one bot state, with the longest stay and its activity text.
type Phase struct {
	State   string  `json:"state"`
	Secs    float64 `json:"secs"`
	Visits  int     `json:"visits"`
	MaxSecs float64 `json:"maxSecs"`
	MaxWhat string  `json:"maxWhat"`
}

// Report is the result of one or more logs.
type Report struct {
	Lines    int       `json:"lines"`
	SpanSecs float64   `json:"spanSecs"`
	FightSec float64   `json:"fightSecs"`
	Phases   []Phase   `json:"phases"`
	Verdicts []Verdict `json:"verdicts"`
	Findings []Finding `json:"findings"`
}

type analyzer struct {
	cfg      Config
	rep      Report
	first    time.Time
	last     time.Time
	prev     time.Time         // the event before this one (a process start closes the stay at it)
	tier     map[string]string // monster id -> tier of the current fight
	counts   map[string]int
	secs     map[string]float64
	phases   map[string]*Phase
	curState string
	curWhat  string
	curAt    time.Time
	zero     []time.Time // times of fight.tick records with 0 ticks
	inNest   bool
	nestPrev time.Time
	packFull time.Time
	depth    int // fights started and not yet ended
	depthAt  time.Time
	nestIdx  int // index in Findings of the open nesting episode, -1 when none
	nestMax  int
	pinIdx   int // the last pinned fight record's finding, to fold a stack of them into one episode
	pinAt    time.Time
	sawDrink bool // the log has engage drink lines, so the fight summary is not counted again
}

var (
	guardRe = regexp.MustCompile(`^guard: (?:reflex )?drank (.+) at life (\d+)%`)
	noRoom  = regexp.MustCompile(`(\d+)x no room`)
)

// Analyze reads one log.
func Analyze(r io.Reader, cfg Config) (Report, error) {
	a := &analyzer{nestIdx: -1, cfg: cfg, tier: map[string]string{}, counts: map[string]int{}, secs: map[string]float64{}, phases: map[string]*Phase{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		if e, ok := ParseLine(sc.Bytes()); ok {
			a.feed(e)
		}
	}
	a.endState()
	return a.finish(), sc.Err()
}

func (a *analyzer) add(d string, at time.Time, secs float64, format string, args ...any) {
	a.counts[d]++
	a.secs[d] += secs
	a.rep.Findings = append(a.rep.Findings, Finding{Detector: d, At: at, Secs: secs, Detail: fmt.Sprintf(format, args...)})
}

func (a *analyzer) feed(e Event) {
	a.rep.Lines++
	if !e.T.IsZero() {
		if a.first.IsZero() {
			a.first = e.T
		}
		a.prev, a.last = a.last, e.T
	}
	if rest, ok := strings.CutPrefix(e.Msg, "combat fight area="); ok { // the fight summary carries its fields inside the message
		kv := parseText("area=" + rest)
		for k, v := range kv {
			if _, has := e.KV[k]; !has {
				e.KV[k] = v
			}
		}
		e.Msg = "combat fight"
	}
	switch e.Msg {
	case "combat fight":
		if n := e.Int("potions"); n > 0 && !a.sawDrink && e.Int("minlife") >= a.cfg.WasteLifePct && manaOK(e) {
			a.add(DPotions, e.T, 0, "%d potion(s) in a fight that never fell below %d%% life (damage %d, mana %d%% after)", n, e.Int("minlife"), e.Int("damage"), e.Int("mana"))
			a.counts[DPotions] += n - 1
		}
	case "potion: pack drink":
		if mx := e.Int("max"); mx > 0 && e.Int("life")*100/mx >= a.cfg.WasteLifePct && !strings.Contains(e.KV["kind"], "mana") {
			a.add(DPotions, e.T, 0, "pack drink at %d%% life", e.Int("life")*100/mx)
		}
	case "cast expect failed":
		a.add(DNothing, e.T, 0, "%s: %s", e.KV["skill"], e.KV["reason"])
	case "combat fight.tick":
		a.tick(e)
	case "sched: late tick":
		a.add(DNested, e.T, 0, "late scheduler tick, gap %s (expected %s)", e.KV["gap"], e.KV["expected"])
	case "invariant: a nested fight was refused":
		a.add(DNested, e.T, 0, "nested fight refused at depth %s (refused %s)", e.KV["depth"], e.KV["refused"])
	case "loot: pack full, item left on the ground":
		a.packFull = e.T
		a.add(DLoot, e.T, 0, "pack full, left %s", e.KV["item"])
	case "loot deferred: hostiles still in reach after the clear":
		a.add(DLoot, e.T, 0, "pickup deferred, hostiles in reach")
	case "state":
		a.state(e)
	case "final status", "supervise: child ended, not restarting", "supervise: child ended":
		a.endStateAt(e.T) // the process ended: a stay does not run on into the next process (card stalls: the Neo 10 hour stay)
	case "d2bot start":
		if !a.prev.IsZero() {
			a.endStateAt(a.prev)
		}
	case "journal":
		a.journal(e)
	default:
		if m := guardRe.FindStringSubmatch(e.Msg); m != nil {
			if pct, _ := strconv.Atoi(m[2]); pct >= a.cfg.WasteLifePct {
				a.add(DPotions, e.T, 0, "guard drank %s at %d%% life", m[1], pct)
			}
		} else if strings.HasPrefix(e.Msg, "loot: ") && strings.Contains(e.Msg, " seen, picked ") {
			if m := noRoom.FindStringSubmatch(e.Msg); m != nil && e.T.Sub(a.packFull) > 5*time.Second { // else the pack-full line already counted it
				n, _ := strconv.Atoi(m[1])
				a.add(DLoot, e.T, 0, "%d item(s) skipped, no room", n)
				a.counts[DLoot] += n - 1
			}
		}
	}
}

func (a *analyzer) journal(e Event) {
	switch e.KV["ev"] {
	case "fight":
		if e.KV["phase"] == "start" {
			clear(a.tier)
			if e.T.Sub(a.depthAt) > time.Minute {
				a.depth = 0 // end lines can be lost; do not let the depth leak across a long gap
			}
			a.depth++
			a.depthAt = e.T
			if a.depth > a.cfg.NestAllowed {
				if a.nestIdx < 0 {
					a.add(DNested, e.T, 0, "")
					a.nestIdx, a.nestMax = len(a.rep.Findings)-1, 0
				}
				a.nestMax = max(a.nestMax, a.depth)
				a.rep.Findings[a.nestIdx].Detail = fmt.Sprintf("a fight started inside a fight, depth up to %d (from fight %s)", a.nestMax, e.KV["fight"])
			}
		} else if e.KV["phase"] == "end" {
			if a.depth <= 1 { // nested records overlap their outer fight; count the outermost only
				a.rep.FightSec += e.Float("dur") / 1000
			}
			if a.depth = max(a.depth-1, 0); a.depth <= a.cfg.NestAllowed {
				a.nestIdx = -1
			}
		}
	case "engage":
		id := e.KV["id"]
		switch e.KV["code"] {
		case "target_acquired", "target_switch":
			a.tier[id] = e.KV["tier"]
		case "preempted_by":
			if strings.HasPrefix(e.KV["act"], "drink") {
				a.sawDrink = true
				if hp := e.Int("hp"); hp >= a.cfg.WasteLifePct && e.KV["act"] != "drink-mana" {
					a.add(DPotions, e.T, 0, "%s chosen at %d%% life", e.KV["act"], hp)
				}
			}
		case "cast_failed":
			a.add(DNothing, e.T, 0, "cast failed on %s", e.KV["mon"])
		case "attack":
			if e.KV["hostiles"] == "0" {
				a.add(DNothing, e.T, 0, "attack with no hostile in range (%s)", e.KV["skill"])
			}
		case "idle":
			ms := time.Duration(e.Int("ms")) * time.Millisecond
			secs := ms.Seconds()
			if ms >= a.cfg.BossIdle && a.tier[id] == "boss" && e.Int("dist") <= a.cfg.BossReach {
				a.add(DBoss, e.T, secs, "boss %s alive at dist %d, no attack for %.1fs (%s)", e.KV["mon"], e.Int("dist"), secs, e.KV["cause"])
			}
			if ms >= a.cfg.PinIdle && e.Int("hostiles") > 0 && e.Int("dist") <= a.cfg.PinDist {
				a.add(DPinned, e.T, secs, "no attack for %.1fs with %d hostile(s), %s at dist %d (%s)", secs, e.Int("hostiles"), e.KV["mon"], e.Int("dist"), e.KV["cause"])
			}
		}
	}
}

// tick reads a fight.tick record: a fight with no attack for a long time with hostiles near is pinned time, and fight
// records that all end at once with 0 ticks are the signature of fights nested inside each other (the Neo incident).
func (a *analyzer) tick(e Event) {
	sec := e.Float("sec")
	if e.Int("attacks") == 0 && sec >= a.cfg.PinIdle.Seconds() && e.Int("maxHostiles") > 0 {
		if a.pinIdx > 0 && e.T.Sub(a.pinAt) <= a.cfg.NestWindow { // a stack of records ending together is one episode
			f := &a.rep.Findings[a.pinIdx-1]
			if sec > f.Secs {
				a.secs[DPinned] += sec - f.Secs
				f.Secs = sec
				f.Detail = fmt.Sprintf("fight of %.0fs with 0 attacks, %d hostiles at most (ticks %d, end %s), a stack of nested records", sec, e.Int("maxHostiles"), e.Int("ticks"), e.KV["end"])
			}
			a.pinAt = e.T
			goto nest
		}
		a.pinIdx, a.pinAt = len(a.rep.Findings)+1, e.T
		a.add(DPinned, e.T, sec, "fight of %.0fs with 0 attacks, %d hostiles at most (ticks %d, end %s)", sec, e.Int("maxHostiles"), e.Int("ticks"), e.KV["end"])
	}
nest:
	if e.Int("ticks") != 0 {
		return
	}
	w := a.zero[:0]
	for _, t := range a.zero {
		if e.T.Sub(t) <= a.cfg.NestWindow {
			w = append(w, t)
		}
	}
	a.zero = append(w, e.T)
	if len(a.zero) >= 3 {
		if !a.inNest || e.T.Sub(a.nestPrev) > a.cfg.NestWindow {
			a.add(DNested, e.T, 0, "fights unwinding together: %d fight records with 0 ticks within %s, longest %.0fs (nested fights)", len(a.zero), a.cfg.NestWindow, sec)
		}
		a.inNest = true
	} else if e.T.Sub(a.nestPrev) > a.cfg.NestWindow {
		a.inNest = false
	}
	a.nestPrev = e.T
}

func (a *analyzer) state(e Event) {
	a.endStateAt(e.T)
	a.curState, a.curWhat, a.curAt = e.KV["to"], e.KV["activity"], e.T
}

func (a *analyzer) endState() { a.endStateAt(a.last) }

func (a *analyzer) endStateAt(t time.Time) {
	if a.curState == "" || t.Before(a.curAt) {
		return
	}
	d := t.Sub(a.curAt).Seconds()
	p := a.phases[a.curState]
	if p == nil {
		p = &Phase{State: a.curState}
		a.phases[a.curState] = p
	}
	p.Secs += d
	p.Visits++
	if d > p.MaxSecs {
		p.MaxSecs, p.MaxWhat = d, a.curWhat
	}
	a.curState = ""
}

func (a *analyzer) finish() Report {
	r := a.rep
	if !a.first.IsZero() {
		r.SpanSecs = a.last.Sub(a.first).Seconds()
	}
	for _, p := range a.phases {
		r.Phases = append(r.Phases, *p)
	}
	sort.Slice(r.Phases, func(i, j int) bool { return r.Phases[i].Secs > r.Phases[j].Secs })
	a.rep = r
	for _, d := range order {
		r.Verdicts = append(r.Verdicts, a.verdict(d))
	}
	return r
}

func (a *analyzer) verdict(d string) Verdict {
	v := Verdict{Detector: d, Count: a.counts[d], Secs: a.secs[d]}
	r := a.rep
	switch d {
	case DPhase:
		switch {
		case len(r.Phases) > 0:
			p := r.Phases[0]
			v.Count = len(r.Phases)
			v.Line = fmt.Sprintf("%.0fs of %.0fs in %s (%d visits, longest %.0fs: %s); fights %.0fs", p.Secs, r.SpanSecs, p.State, p.Visits, p.MaxSecs, p.MaxWhat, r.FightSec)
		case r.SpanSecs > 0:
			v.Line = fmt.Sprintf("no state lines in this log; fights %.0fs of %.0fs (%.0f%%)", r.FightSec, r.SpanSecs, 100*r.FightSec/r.SpanSecs)
		default:
			v.Line = "no timed lines"
		}
		return v
	case DPotions:
		v.Line = pick(v.Count, "no potion drunk above the life threshold", "%[1]d potion(s) drunk at or above the waste threshold")
	case DBoss:
		v.Line = pick(v.Count, "no boss idle in reach", "%[1]d time(s) a live boss in reach was not attacked, %.0[2]fs in all")
	case DNothing:
		v.Line = pick(v.Count, "no cast or attack that hit nothing", "%[1]d cast(s) or attack(s) with no effect or no target")
	case DLoot:
		v.Line = pick(v.Count, "no loot left in reach", "%[1]d item(s) left on the ground")
	case DNested:
		v.Line = pick(v.Count, "no nested fight or late tick", "%[1]d nested-fight or late-tick event(s)")
	case DPinned:
		v.Line = pick(v.Count, "no pinned time", "%[1]d pinned episode(s), %.0[2]fs without a swing")
	}
	if v.Count > 0 && strings.Count(v.Line, "%") > 0 {
		v.Line = fmt.Sprintf(v.Line, v.Count, v.Secs)
	}
	return v
}

func pick(n int, clean, bad string) string {
	if n == 0 {
		return clean
	}
	return bad
}

// Merge sums reports of several logs (counts, seconds, findings; phases by state).
func Merge(rs []Report) Report {
	var m Report
	ph := map[string]*Phase{}
	counts, secs := map[string]int{}, map[string]float64{}
	for _, r := range rs {
		m.Lines += r.Lines
		m.SpanSecs += r.SpanSecs
		m.FightSec += r.FightSec
		m.Findings = append(m.Findings, r.Findings...)
		for _, v := range r.Verdicts {
			counts[v.Detector] += v.Count
			secs[v.Detector] += v.Secs
		}
		for _, p := range r.Phases {
			q := ph[p.State]
			if q == nil {
				q = &Phase{State: p.State}
				ph[p.State] = q
			}
			q.Secs += p.Secs
			q.Visits += p.Visits
			if p.MaxSecs > q.MaxSecs {
				q.MaxSecs, q.MaxWhat = p.MaxSecs, p.MaxWhat
			}
		}
	}
	for _, p := range ph {
		m.Phases = append(m.Phases, *p)
	}
	sort.Slice(m.Phases, func(i, j int) bool { return m.Phases[i].Secs > m.Phases[j].Secs })
	a := &analyzer{counts: counts, secs: secs, rep: m}
	a.phases = ph
	for _, d := range order {
		m.Verdicts = append(m.Verdicts, a.verdict(d))
	}
	return m
}

// Render prints the verdict table, the phase table and the first few findings of each detector.
func Render(w io.Writer, r Report, perDetector int) {
	fmt.Fprintf(w, "trace detectors: %d lines, %.0fs of log\n\n%-20s %6s %8s  %s\n", r.Lines, r.SpanSecs, "detector", "count", "secs", "verdict")
	for _, v := range r.Verdicts {
		fmt.Fprintf(w, "%-20s %6d %8.0f  %s\n", v.Detector, v.Count, v.Secs, v.Line)
	}
	if len(r.Phases) > 0 {
		fmt.Fprintf(w, "\n%-14s %8s %6s %8s  %s\n", "phase", "secs", "visits", "longest", "longest was")
		for i, p := range r.Phases {
			if i == 8 {
				break
			}
			fmt.Fprintf(w, "%-14s %8.0f %6d %8.0f  %s\n", p.State, p.Secs, p.Visits, p.MaxSecs, p.MaxWhat)
		}
	}
	for _, d := range order {
		n := 0
		for _, f := range r.Findings {
			if f.Detector != d {
				continue
			}
			if n == 0 {
				fmt.Fprintf(w, "\n%s:\n", d)
			}
			if n++; n > perDetector {
				break
			}
			fmt.Fprintf(w, "  %s  %s\n", f.At.Format("15:04:05.0"), f.Detail)
		}
	}
}

// manaOK says the potion in a fight summary was not a mana potion: the summary counts both kinds, so a drink at high
// life is only called a waste when mana ended high too (a heuristic, U), or when the line has no mana field.
func manaOK(e Event) bool {
	_, has := e.KV["mana"]
	return !has || e.Int("mana") >= 50
}
