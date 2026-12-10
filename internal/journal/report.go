package journal

import (
	"d2lod-bot/internal/attempt"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// Options of Render.
type Options struct {
	Timeline int // how many timeline entries to print (0: 30)
	Areas    int // how many areas of the profile (0: 12)
}

func clock(t time.Time, base time.Time) string {
	if t.IsZero() {
		return "--:--:--"
	}
	if base.IsZero() {
		return t.Format("15:04:05")
	}
	d := t.Sub(base)
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("+%02d:%02d:%02d", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60)
}

func dur(ms int64) string {
	d := time.Duration(ms) * time.Millisecond
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// Anomalies are the watchdog findings the log itself shows (the live bot runs the same checks as invariant rows).
func (m *Model) Anomalies() []string {
	var out []string
	for q, g := range m.gates {
		if n := g.flaps(); n >= FlapCount {
			out = append(out, fmt.Sprintf("gate flapping: %s toggled %d times inside %d s", q, n, FlapSecs))
		}
	}
	for b, n := range m.LevelerKills() {
		out = append(out, fmt.Sprintf("LEVELER-KILL: %s died %d time(s) to the leveler's plain clear (path=leveler); labelled, never counts for official or gate results", b, n))
	}
	for b, n := range m.bossKills {
		n -= m.pathKills[b][attempt.PathLeveler] + m.pathKills[b][attempt.PathBoard] // the labelled kills are said above or inside a run
		if br := m.bosses[b]; n > 0 && (br == nil || br.killed == 0) {
			out = append(out, fmt.Sprintf("boss killed outside its chunk: %s died %d time(s) to the general fight, no boss run killed it", b, n))
		}
	}
	if m.hasTick && !m.hasGate && !m.hasStart && m.Journal == 0 {
		out = append(out, "no act gate line and no quest start line in the whole log (U: the log may predate those lines)")
	}
	sort.Strings(out)
	return out
}

// Render prints the report.
func (m *Model) Render(w io.Writer, o Options) {
	m.Finish()
	if o.Timeline <= 0 {
		o.Timeline = 30
	}
	if o.Areas <= 0 {
		o.Areas = 12
	}
	base := m.First
	span := m.Last.Sub(m.First).Round(time.Second)
	fmt.Fprintf(w, "d2why: %d lines, game time span %s\n", m.Lines, span)
	if m.Degraded() {
		fmt.Fprintln(w, "mode: DEGRADED (no journal lines: read the older act gate, park, split, tick and minute lines; decision codes, refusals and run status changes are not available)")
	} else {
		fmt.Fprintf(w, "mode: journal (%d journal lines)\n", m.Journal)
	}

	fmt.Fprintln(w, "\nFINAL STATE")
	fmt.Fprintf(w, "  area=%s family=%s goal=%s step=%s clvl=%d\n", dash(m.Area), dash(m.Family), dash(m.Goal), dash(m.Step), m.Clvl)
	fmt.Fprintf(w, "  last decision: %s\n", dash(m.Decision))
	runs := keys(m.Runs)
	for _, k := range runs {
		fmt.Fprintf(w, "  board run %s: %s\n", k, m.Runs[k])
	}

	fmt.Fprintln(w, "\nHELD BACK NOW")
	if len(m.Holds) == 0 {
		fmt.Fprintln(w, "  (nothing standing)")
	}
	hk := make([]string, 0, len(m.Holds))
	for k := range m.Holds {
		hk = append(hk, k)
	}
	sort.Strings(hk)
	for _, k := range hk {
		h := m.Holds[k]
		fmt.Fprintf(w, "  [%s] %s since %s age %s: %s\n", h.Kind, strings.TrimPrefix(k, h.Kind+":"), clock(h.Since, base), m.Last.Sub(h.Since).Round(time.Second), h.Detail)
	}
	if an := m.Anomalies(); len(an) > 0 {
		fmt.Fprintln(w, "\nANOMALIES")
		for _, a := range an {
			fmt.Fprintln(w, "  ! "+a)
		}
	}

	fmt.Fprintf(w, "\nHELD-BACK TIMELINE (last %d)\n", o.Timeline)
	lines := collapse(m.Timeline, base)
	if len(lines) > o.Timeline {
		fmt.Fprintf(w, "  ... %d earlier entries\n", len(lines)-o.Timeline)
		lines = lines[len(lines)-o.Timeline:]
	}
	for _, s := range lines {
		fmt.Fprintln(w, "  "+s)
	}

	p := m.Prof
	fmt.Fprintf(w, "\nPROFILE (source: %s)\n", dash(p.Source))
	fmt.Fprintf(w, "  parks=%d town trips=%d deaths=%d splits=%d\n", p.Parks, p.TownTrips, p.Deaths, p.Splits)
	for i, k := range topByMillis(p.Millis) {
		if i == o.Areas {
			break
		}
		fmt.Fprintf(w, "  area %-24s %s\n", k, dur(p.Millis[k]))
	}
	for _, k := range topByMillis(p.Family) {
		fmt.Fprintf(w, "  family %-22s %s\n", k, dur(p.Family[k]))
	}
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func keys[V any](mp map[string]V) []string {
	out := make([]string, 0, len(mp))
	for k := range mp {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func topByMillis(mp map[string]int64) []string {
	out := keys(mp)
	sort.SliceStable(out, func(i, j int) bool { return mp[out[i]] > mp[out[j]] })
	return out
}

// collapse prints the timeline, folding a run of gate entries of one quest (a flapping gate) into one line.
func collapse(items []Item, base time.Time) []string {
	var out []string
	for i := 0; i < len(items); {
		it := items[i]
		j := i
		if it.Kind == "gate" {
			for j+1 < len(items) && items[j+1].Kind == "gate" && items[j+1].Key == it.Key {
				j++
			}
		}
		switch {
		case j-i >= 3:
			out = append(out, fmt.Sprintf("%s .. %s gate %s changed %d times, last: %s", clock(it.T, base), clock(items[j].T, base), it.Key, j-i+1, strings.TrimPrefix(items[j].Text, "gate ")))
		default:
			for k := i; k <= j; k++ {
				s := fmt.Sprintf("%s %-9s %s", clock(items[k].T, base), items[k].Kind, items[k].Text)
				if b := items[k].Before; len(b) > 0 {
					s += "\n      after: " + strings.Join(b, " > ")
				}
				out = append(out, s)
			}
		}
		i = j + 1
	}
	return out
}

// Answer is the result of WhyNot.
type Answer struct {
	Target   string   `json:"target"`
	Verdict  string   `json:"verdict"`
	Evidence []string `json:"evidence"`
	Degraded bool     `json:"degraded"`
}

// WhyNot answers "why is the boss or quest not starting" from the reduced log. aliases are the quest ids and boss names
// that mean the target (cmd/d2why resolves them from the board data); the target itself always counts.
func (m *Model) WhyNot(target string, aliases []string) Answer {
	m.Finish()
	names := map[string]bool{strings.ToLower(target): true}
	for _, a := range aliases {
		names[strings.ToLower(a)] = true
	}
	match := func(s string) bool {
		s = strings.ToLower(s)
		for n := range names {
			if n != "" && strings.Contains(s, n) {
				return true
			}
		}
		return false
	}
	a := Answer{Target: target, Degraded: m.Degraded()}
	ev := func(f string, x ...any) { a.Evidence = append(a.Evidence, fmt.Sprintf(f, x...)) }
	base := m.First

	var killedBy, ranBoss, kills, lev int
	for n := range names {
		lev += m.pathKills[n][attempt.PathLeveler]
		kills += m.kills[n]
		if br := m.bosses[n]; br != nil {
			ranBoss += br.runs
			killedBy += br.killed
		}
	}
	gate := ""
	var g *gateTrack
	for q, gt := range m.gates {
		if match(q) {
			gate, g = q, gt
		}
	}
	var parks []Item
	for _, it := range m.Timeline {
		if it.Kind == "park" && match(it.Key+" "+it.Text) {
			parks = append(parks, it)
		}
	}
	var hold *Hold
	for k, h := range m.Holds {
		if (h.Kind == "hold" || h.Kind == "refusal") && match(h.Detail+" "+k) {
			hold = h
		}
	}

	switch {
	case killedBy > 0:
		a.Verdict = "it did start and the boss run killed it"
		ev("boss run killed=true for %d run(s)", killedBy)
	case lev > 0:
		a.Verdict = "killed by the leveler's plain clear (path=leveler), outside a board run: labelled, and it does not count for official or gate results"
		ev("%d combat kill line(s) with path=leveler, %d boss run line(s)", lev, ranBoss)
	case kills > 0 && ranBoss == 0:
		a.Verdict = "already dead: the general fight killed it outside its chunk, so the chunk reads done or never gets its run"
		ev("%d combat kill line(s) of this monster and no boss run line for it", kills)
	case len(parks) > 0 && m.Runs[lastKey(parks)] == "parked":
		p := parks[len(parks)-1]
		a.Verdict = "its chunk is parked: " + strings.TrimPrefix(p.Text, p.Key+" parked: ")
		ev("%s parked at %s", p.Key, clock(p.T, base))
	case g != nil && !g.met:
		a.Verdict = "the act gate holds it back: " + g.short
		ev("gate %s unmet since %s; %d toggle(s) in the log", gate, clock(m.Holds["gate:"+gate].Since, base), len(g.toggles))
	case hold != nil:
		a.Verdict = "the auto-start is held back: " + hold.Detail
		ev("hold since %s", clock(hold.Since, base))
	case g != nil && g.met && ranBoss == 0:
		a.Verdict = "its gate is met but no boss run started: the board did not start it (look at the auto-start hold and the run status lines)"
		ev("gate %s met, %d evaluation(s)", gate, g.evals)
	case g == nil && !m.hasGate:
		a.Verdict = "never evaluated: no act gate line for it anywhere in the log"
		ev("0 act gate lines, %d quest start line(s) seen: %v", boolInt(m.hasStart), m.hasStart)
	default:
		a.Verdict = "no evidence in this log for this target"
	}
	if g != nil {
		if n := g.flaps(); n >= FlapCount {
			ev("the gate flapped: %d toggles inside %d s", n, FlapSecs)
		}
	}
	for _, p := range parks {
		ev("park %s: %s", clock(p.T, base), p.Text)
	}
	if ranBoss > 0 {
		ev("%d boss run line(s), %d killed", ranBoss, killedBy)
	}
	if a.Degraded {
		ev("degraded log (no journal lines): decision codes and run status changes were not recorded")
	}
	return a
}

func lastKey(items []Item) string { return items[len(items)-1].Key }

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// RenderAnswer prints a WhyNot answer.
func RenderAnswer(w io.Writer, a Answer) {
	fmt.Fprintf(w, "WHY NOT %s\n  verdict: %s\n", a.Target, a.Verdict)
	for _, e := range a.Evidence {
		fmt.Fprintln(w, "  - "+e)
	}
}
