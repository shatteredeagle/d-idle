package journal

import (
	"fmt"
	"sort"
	"strings"
)

// The fight trace: per-fight symptom metrics and the event list the HTML timeline draws (docs/journal.md "Fight trace").
// It reads the engage and fight lines (journal log lines, card fighttrace); on a log without them it falls back to the
// older `combat fight.tick` summary lines and says so (DEGRADED).

// FEvent is one engage line of a fight; T is ms from the fight start.
type FEvent struct {
	T        int64  `json:"t"`
	Code     string `json:"code"`
	Sub      string `json:"sub,omitempty"` // the family of a preempt, the reason of a failed cast
	Cause    string `json:"cause,omitempty"`
	ID       int64  `json:"id,omitempty"`
	Mon      string `json:"mon,omitempty"`
	Tier     string `json:"tier,omitempty"`
	Dist     int    `json:"dist,omitempty"`
	Hostiles int    `json:"hostiles"`
	HP       int    `json:"hp"`
	Skill    string `json:"skill,omitempty"`
	N        int    `json:"n,omitempty"`  // attacks an attack line stands for
	Ms       int64  `json:"ms,omitempty"` // length of an idle stretch
	Why      string `json:"why,omitempty"`
}

// Cause is one interruption cause of a fight: lines written (a floor: the lines are rate limited) and idle time.
type Cause struct {
	Lines  int   `json:"lines"`
	IdleMs int64 `json:"idleMs"`
}

// Fight is one Clear or Kill of the hero.
type Fight struct {
	Hero     string   `json:"hero"`
	ID       int64    `json:"id"`      // vtMs of the start, the key of its lines
	StartMs  int64    `json:"startMs"` // vtMs (wall ms in degraded mode)
	Level    int      `json:"level,omitempty"`
	Area     int      `json:"area,omitempty"`
	DurMs    int64    `json:"durMs"`
	Open     bool     `json:"open,omitempty"` // no end line yet (a live log)
	End      string   `json:"end,omitempty"`
	Kills    int      `json:"kills"`
	Attacks  int      `json:"attacks"`
	Switches int      `json:"switches"`
	Ticks    int      `json:"ticks,omitempty"` // degraded: engage ticks
	Moves    int      `json:"moves,omitempty"` // degraded: approach, kite, dodge and back-off steps
	LastNo   string   `json:"lastNoCast,omitempty"`
	MaxHost  int      `json:"maxHostiles"`
	Lines    int      `json:"lines"`
	Supp     int      `json:"suppressed"`
	Events   []FEvent `json:"events,omitempty"`
	Degraded bool     `json:"degraded,omitempty"`

	IdleMs        int64             `json:"idleMs"`
	IdleBy        map[string]int64  `json:"idleBy,omitempty"`
	Causes        map[string]*Cause `json:"causes,omitempty"`
	AttacksPerSec float64           `json:"attacksPerSec"`
	IdlePct       float64           `json:"idlePct"`
	FirstAtkMs    int64             `json:"firstAttackMs"` // -1: none
	Thrash        int               `json:"thrash"`        // A -> B -> A target switches
	NeverAtk      int               `json:"adjacentNeverAttacked"`
	hadEnd        bool
	seq           []int64
	seen          map[int64]int // id -> nearest distance seen
	targeted      map[int64]bool
	idleEvents    int64
}

// Outside is a pre-emption written outside any fight (the goal chain doing something else with hostiles near).
type Outside struct {
	T        int64  `json:"t"` // vtMs
	Family   string `json:"family"`
	By       string `json:"by"`
	Hostiles int    `json:"hostiles"`
	HP       int    `json:"hp"`
}

// HeroSummary is the across-fights line of one hero class.
type HeroSummary struct {
	Hero          string         `json:"hero"`
	Fights        int            `json:"fights"`
	DurMs         int64          `json:"durMs"`
	Kills         int            `json:"kills"`
	Attacks       int            `json:"attacks"`
	AttacksPerSec float64        `json:"attacksPerSec"`
	IdlePct       float64        `json:"idlePct"`                   // idle with hostiles in range over fight time (journal mode only)
	NoAttackTicks float64        `json:"noAttackTickPct,omitempty"` // degraded: ticks that neither attacked nor moved
	ThrashPer100  float64        `json:"thrashPer100Switches"`
	SwitchPerMin  float64        `json:"switchesPerMin"`
	MedFirstAtkMs int64          `json:"medianFirstAttackMs"`
	NeverAtk      int            `json:"adjacentNeverAttacked"`
	MaxIdleMs     int64          `json:"worstIdleMs"`
	LastNoCast    map[string]int `json:"lastNoCast,omitempty"` // degraded: the last reason a tick did not cast, per fight
}

// FightModel reduces the fight lines of a log.
type FightModel struct {
	Degraded bool          `json:"degraded"`
	Fights   []*Fight      `json:"fights"`
	Outside  []Outside     `json:"outside,omitempty"`
	Summary  []HeroSummary `json:"summary"`
	Worst    []Worst       `json:"worst"`
	Hero     string        `json:"-"` // label for a log that does not name its hero (degraded mode)
	FirstMs  int64         `json:"firstMs"`

	byID  map[int64]*Fight
	ticks []Line // degraded: combat fight.tick lines
}

// Worst is one of the longest idle-with-hostiles stretches.
type Worst struct {
	Fight int64  `json:"fight"` // index into Fights
	Hero  string `json:"hero"`
	T     int64  `json:"t"` // ms from the fight start
	Ms    int64  `json:"ms"`
	Cause string `json:"cause"`
	Host  int    `json:"hostiles"`
}

func NewFightModel() *FightModel { return &FightModel{byID: map[int64]*Fight{}} }

func (fm *FightModel) wallMs(l Line) int64 {
	if l.VT > 0 {
		return l.VT
	}
	return l.Wall.UnixMilli()
}

// Feed takes one parsed line.
func (fm *FightModel) Feed(l Line) {
	if t := fm.wallMs(l); fm.FirstMs == 0 || (t > 0 && t < fm.FirstMs) {
		fm.FirstMs = t
	}
	if l.Msg == "combat fight.tick" {
		fm.ticks = append(fm.ticks, l)
		return
	}
	if l.Msg != Msg {
		return
	}
	switch l.Get("ev") {
	case EvFight:
		id := int64(l.Int("fight"))
		f := fm.byID[id]
		if f == nil {
			f = fm.newFight(id)
		}
		switch l.Get("phase") {
		case "start":
			f.Hero, f.Level, f.Area, f.StartMs = l.Get("hero"), l.Int("level"), l.Int("area"), l.VT
		case "end":
			f.hadEnd, f.Open = true, false
			f.DurMs, f.Kills, f.Attacks, f.Switches = int64(l.Int("dur")), l.Int("kills"), l.Int("attacks"), l.Int("switches")
			f.IdleMs, f.MaxHost, f.Lines, f.Supp, f.End = int64(l.Int("idleMs")), l.Int("maxHostiles"), l.Int("lines"), l.Int("suppressed"), l.Get("end")
			f.IdleBy = parseIdleBy(l.Get("idleBy"))
		}
	case EvEngage:
		id := int64(l.Int("fight"))
		if id == 0 {
			fm.Outside = append(fm.Outside, Outside{T: l.VT, Family: l.Get("family"), By: l.Get("by"), Hostiles: l.Int("hostiles"), HP: l.Int("hp")})
			return
		}
		f := fm.byID[id]
		if f == nil {
			f = fm.newFight(id)
			f.StartMs = id
		}
		fm.engage(f, l)
	}
}

func (fm *FightModel) newFight(id int64) *Fight {
	f := &Fight{ID: id, StartMs: id, Open: true, FirstAtkMs: -1, seen: map[int64]int{}, targeted: map[int64]bool{}, Hero: fm.Hero}
	fm.byID[id] = f
	fm.Fights = append(fm.Fights, f)
	return f
}

func parseIdleBy(s string) map[string]int64 {
	out := map[string]int64{}
	for _, p := range strings.Split(s, ",") {
		if k, v, ok := strings.Cut(p, "="); ok {
			var n int64
			fmt.Sscan(v, &n)
			out[k] = n
		}
	}
	return out
}

func (fm *FightModel) engage(f *Fight, l Line) {
	e := FEvent{T: l.VT - f.StartMs, Code: l.Get("code"), Sub: firstOf(l.Get("family"), l.Get("reason")), ID: int64(l.Int("id")), Mon: l.Get("mon"),
		Tier: l.Get("tier"), Dist: l.Int("dist"), Hostiles: l.Int("hostiles"), HP: l.Int("hp"), Skill: l.Get("skill"), N: l.Int("n"), Ms: int64(l.Int("ms")),
		Cause: l.Get("cause"), Why: firstOf(l.Get("why"), l.Get("act"), l.Get("by"))}
	f.Events = append(f.Events, e)
	if l.VT-f.StartMs > f.DurMs && !f.hadEnd {
		f.DurMs = l.VT - f.StartMs
	}
	if e.ID != 0 {
		if d, ok := f.seen[e.ID]; !ok || e.Dist < d {
			f.seen[e.ID] = e.Dist
		}
	}
	switch e.Code {
	case CodeTargetAcquired:
		f.targeted[e.ID] = true
		f.seq = append(f.seq[:0], e.ID)
	case CodeTargetSwitch:
		f.targeted[e.ID] = true
		if n := len(f.seq); n >= 2 && f.seq[n-2] == e.ID && f.seq[n-1] != e.ID {
			f.Thrash++
		}
		f.seq = append(f.seq, e.ID)
	case CodeTargetLost, CodeTargetDead:
		f.seq = f.seq[:0]
	case CodeAttack:
		if f.FirstAtkMs < 0 {
			f.FirstAtkMs = e.T
		}
		if !f.hadEnd {
			f.Attacks += e.N
		}
	case CodeIdle:
		f.idleEvents += e.Ms
	}
	if e.Hostiles > f.MaxHost && !f.hadEnd {
		f.MaxHost = e.Hostiles
	}
}

// Finish derives the metrics; call it once the log is read (it may be called again after more lines).
func (fm *FightModel) Finish() {
	jf := 0
	for _, f := range fm.Fights {
		if !f.Degraded {
			jf++
		}
	}
	fm.Degraded = jf == 0
	if fm.Degraded {
		fm.Fights = fm.degradedFights()
	}
	sort.SliceStable(fm.Fights, func(i, j int) bool { return fm.Fights[i].StartMs < fm.Fights[j].StartMs })
	for _, f := range fm.Fights {
		f.derive()
	}
	fm.summarize()
}

func (f *Fight) derive() {
	if f.DurMs > 0 {
		f.AttacksPerSec = float64(f.Attacks) / (float64(f.DurMs) / 1000)
	}
	if f.Degraded {
		return
	}
	if !f.hadEnd {
		f.IdleMs = f.idleEvents
	}
	if f.DurMs > 0 {
		f.IdlePct = 100 * float64(f.IdleMs) / float64(f.DurMs)
	}
	if f.IdleBy == nil || !f.hadEnd {
		f.IdleBy = map[string]int64{}
	}
	f.Causes = map[string]*Cause{}
	for _, e := range f.Events {
		switch e.Code {
		case CodeAttack, CodeIdle, CodeTargetAcquired, CodeTargetSwitch, CodeTargetDead, CodeTargetLost:
			continue
		}
		k := e.Code
		if e.Sub != "" {
			k += ":" + e.Sub
		}
		c := f.Causes[k]
		if c == nil {
			c = &Cause{}
			f.Causes[k] = c
		}
		c.Lines++
	}
	if len(f.IdleBy) == 0 {
		for _, e := range f.Events {
			if e.Code == CodeIdle {
				f.IdleBy[e.Cause] += e.Ms
			}
		}
	}
	for k, ms := range f.IdleBy {
		c := f.Causes[k]
		if c == nil {
			c = &Cause{}
			f.Causes[k] = c
		}
		c.IdleMs = ms
	}
	// adjacent (within 3 subtiles) monsters seen in a line that were never the target
	f.NeverAtk = 0
	for id, d := range f.seen {
		if d > 0 && d <= 3 && !f.targeted[id] {
			f.NeverAtk++
		}
	}
}

// degradedFights builds one Fight per `combat fight.tick` line: the older summary has the totals but no timeline.
func (fm *FightModel) degradedFights() []*Fight {
	var out []*Fight
	for _, l := range fm.ticks {
		sec := int64(l.Int("sec"))
		end := l.Wall.UnixMilli()
		f := &Fight{Hero: fm.Hero, Degraded: true, ID: end, StartMs: end - sec*1000, DurMs: sec * 1000, Kills: l.Int("kills"), Attacks: l.Int("attacks"),
			Ticks: l.Int("ticks"), Moves: l.Int("moves"), MaxHost: l.Int("maxHostiles"), End: l.Get("end"), LastNo: l.Get("lastNoCast"), FirstAtkMs: -1}
		if v := l.Get("firstAttackSec"); v != "" && v != "-1" {
			var s float64
			fmt.Sscan(v, &s)
			f.FirstAtkMs = int64(s * 1000)
		}
		out = append(out, f)
	}
	return out
}

func (fm *FightModel) summarize() {
	by := map[string][]*Fight{}
	var heroes []string
	for _, f := range fm.Fights {
		h := firstOf(f.Hero, "?")
		if _, ok := by[h]; !ok {
			heroes = append(heroes, h)
		}
		by[h] = append(by[h], f)
	}
	sort.Strings(heroes)
	fm.Summary, fm.Worst = nil, nil
	for _, h := range heroes {
		s := HeroSummary{Hero: h}
		var idle, ticks, noatk, sw, thr int64
		var firsts []int64
		for _, f := range by[h] {
			if f.Degraded && f.LastNo != "" {
				if s.LastNoCast == nil {
					s.LastNoCast = map[string]int{}
				}
				s.LastNoCast[f.LastNo]++
			}
			s.Fights++
			s.DurMs += f.DurMs
			s.Kills += f.Kills
			s.Attacks += f.Attacks
			idle += f.IdleMs
			sw += int64(f.Switches)
			thr += int64(f.Thrash)
			s.NeverAtk += f.NeverAtk
			if f.FirstAtkMs >= 0 {
				firsts = append(firsts, f.FirstAtkMs)
			}
			if f.Degraded {
				ticks += int64(f.Ticks)
				noatk += int64(max(f.Ticks-f.Attacks-f.Moves, 0))
			}
			s.MaxIdleMs = max(s.MaxIdleMs, f.IdleMs)
		}
		if s.DurMs > 0 {
			s.AttacksPerSec = float64(s.Attacks) / (float64(s.DurMs) / 1000)
			s.IdlePct = 100 * float64(idle) / float64(s.DurMs)
			s.SwitchPerMin = float64(sw) / (float64(s.DurMs) / 60000)
		}
		if ticks > 0 {
			s.NoAttackTicks = 100 * float64(noatk) / float64(ticks)
		}
		if sw > 0 {
			s.ThrashPer100 = 100 * float64(thr) / float64(sw)
		}
		if len(firsts) > 0 {
			sort.Slice(firsts, func(i, j int) bool { return firsts[i] < firsts[j] })
			s.MedFirstAtkMs = firsts[len(firsts)/2]
		}
		fm.Summary = append(fm.Summary, s)
	}
	for i, f := range fm.Fights {
		for _, e := range f.Events {
			if e.Code == CodeIdle {
				fm.Worst = append(fm.Worst, Worst{Fight: int64(i), Hero: f.Hero, T: e.T - e.Ms, Ms: e.Ms, Cause: e.Cause, Host: e.Hostiles})
			}
		}
	}
	sort.SliceStable(fm.Worst, func(i, j int) bool { return fm.Worst[i].Ms > fm.Worst[j].Ms })
	if len(fm.Worst) > 15 {
		fm.Worst = fm.Worst[:15]
	}
}

// RenderFights prints the per-fight table and the summary.
func (fm *FightModel) RenderFights(w interface{ Write([]byte) (int, error) }, top int) {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	if fm.Degraded {
		p("DEGRADED: this log has no engage lines (written by builds from card fighttrace on); fights come from the older `combat fight.tick` summary lines.\n")
		p("  No idle-with-hostiles time, no target switches, no interruption causes. Shown instead: attacks per second, first-attack latency, and the\n")
		p("  share of engage ticks that neither attacked nor moved (a proxy for idle). Hero label: %s.\n\n", firstOf(fm.Hero, "unknown (use -hero)"))
	}
	if len(fm.Fights) == 0 {
		p("no fights in this log\n")
		return
	}
	p("%d fights\n\n", len(fm.Fights))
	fs := fm.Fights
	if top > 0 && len(fs) > top {
		p("(the %d longest of %d fights; -n changes it)\n", top, len(fs))
		fs = append([]*Fight(nil), fs...)
		sort.SliceStable(fs, func(i, j int) bool { return fs[i].DurMs > fs[j].DurMs })
		fs = fs[:top]
		sort.SliceStable(fs, func(i, j int) bool { return fs[i].StartMs < fs[j].StartMs })
	}
	if fm.Degraded {
		p("%-8s %6s %5s %7s %6s %8s %7s %-14s %s\n", "hero", "sec", "kills", "atk/s", "moves", "1st atk", "noAtk%", "end", "last non-cast")
		for _, f := range fs {
			na := 0.0
			if f.Ticks > 0 {
				na = 100 * float64(max(f.Ticks-f.Attacks-f.Moves, 0)) / float64(f.Ticks)
			}
			p("%-8s %6d %5d %7.2f %6d %8s %6.0f%% %-14s %s\n", firstOf(f.Hero, "?"), f.DurMs/1000, f.Kills, f.AttacksPerSec, f.Moves, secs(f.FirstAtkMs), na, f.End, f.LastNo)
		}
	} else {
		p("%-10s %6s %5s %6s %7s %6s %6s %8s %6s %6s %s\n", "hero", "sec", "kills", "atk/s", "idle", "idle%", "switch", "1st atk", "thrash", "never", "log time")
		for _, f := range fs {
			open := ""
			if f.Open {
				open = " (open)"
			}
			p("%-10s %6.1f %5d %6.2f %7s %5.0f%% %6d %8s %6d %6d %s%s\n", firstOf(f.Hero, "?"), float64(f.DurMs)/1000, f.Kills, f.AttacksPerSec, secs(f.IdleMs), f.IdlePct,
				f.Switches, secs(f.FirstAtkMs), f.Thrash, f.NeverAtk, fm.at(f), open)
		}
		p("\nInterruptions by cause (lines are rate limited, so counts are floors; idle is exact):\n")
		agg := map[string]*Cause{}
		for _, f := range fm.Fights {
			for k, c := range f.Causes {
				a := agg[k]
				if a == nil {
					a = &Cause{}
					agg[k] = a
				}
				a.Lines += c.Lines
				a.IdleMs += c.IdleMs
			}
		}
		keys := make([]string, 0, len(agg))
		for k := range agg {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			return agg[keys[i]].IdleMs > agg[keys[j]].IdleMs || (agg[keys[i]].IdleMs == agg[keys[j]].IdleMs && keys[i] < keys[j])
		})
		for _, k := range keys {
			p("  %-34s %6d lines %9s idle\n", firstOf(k, "none"), agg[k].Lines, secs(agg[k].IdleMs))
		}
		if len(fm.Worst) > 0 {
			p("\nWorst idle-with-hostiles moments:\n")
			for i, wr := range fm.Worst {
				if i >= 8 {
					break
				}
				f := fm.Fights[wr.Fight]
				p("  %7s idle at +%s of fight %s (%s), %d hostiles in range, cause %s\n", secs(wr.Ms), secs(wr.T), fm.at(f), firstOf(wr.Hero, "?"), wr.Host, firstOf(wr.Cause, "none"))
			}
		}
		if len(fm.Outside) > 0 {
			by := map[string]int{}
			for _, o := range fm.Outside {
				by[o.Family+" ("+o.By+")"]++
			}
			p("\nPre-empted outside a fight with hostiles near (lines): %v\n", by)
		}
	}
	p("\nSummary per hero:\n")
	for _, s := range fm.Summary {
		if fm.Degraded {
			p("  %-10s %3d fights %7s %5d kills  %.2f atk/s  no-attack-no-move ticks %.0f%%  median first attack %s\n", s.Hero, s.Fights, secs(s.DurMs), s.Kills, s.AttacksPerSec, s.NoAttackTicks, secs(s.MedFirstAtkMs))
			p("             last non-cast reason of a fight: %s\n", topCounts(s.LastNoCast, 5, s.Fights))
			continue
		}
		p("  %-10s %3d fights %7s %5d kills  %.2f atk/s  idle %.1f%%  switches %.1f/min  thrash %.0f per 100 switches  median first attack %s  worst idle %s  adjacent never attacked %d\n",
			s.Hero, s.Fights, secs(s.DurMs), s.Kills, s.AttacksPerSec, s.IdlePct, s.SwitchPerMin, s.ThrashPer100, secs(s.MedFirstAtkMs), secs(s.MaxIdleMs), s.NeverAtk)
	}
}

func secs(ms int64) string {
	if ms < 0 {
		return "-"
	}
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

func topCounts(m map[string]int, n, total int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return m[keys[i]] > m[keys[j]] || (m[keys[i]] == m[keys[j]] && keys[i] < keys[j]) })
	var parts []string
	for i, k := range keys {
		if i >= n {
			break
		}
		parts = append(parts, fmt.Sprintf("%s %.0f%%", k, 100*float64(m[k])/float64(max(total, 1))))
	}
	return strings.Join(parts, ", ")
}

// at is the start of a fight as m:ss since the first line of the log.
func (fm *FightModel) at(f *Fight) string {
	s := max(f.StartMs-fm.FirstMs, 0) / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
