package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func lvlID(n json.RawMessage) int { v, _ := strconv.Atoi(string(n)); return v }

func itoa(i int) string { return strconv.Itoa(i) }

// Error classes (the ledger's own, parsed from the err text; the bot's "cause" field is not trusted, it says "other"
// for every wrapped route error).
const (
	cNoRoute        = "no_route"            // route layer: no hop sequence from the current level
	cNoExitSeen     = "no_exit_seen"        // "no exit to that level: level N from M"
	cNoExitNothing  = "no_exit_nothing_new" // same, "(nothing new since the last search)"
	cWalkNoChange   = "walk_out_no_change"  // walked to the border, the level did not change
	cDoorFarSide    = "door_far_side"       // ErrFarSideDoor family
	cBarrels        = "blocked_by_objects"  // gate sealed by objects (barrels)
	cMouth          = "exit_trigger"        // click or every way crosses an unwanted exit's trigger area
	cCutOff         = "cut_off"             // gate on the map, not reachable
	cEmptyPath      = "already_there"       // "already there: empty path"
	cEndedElsewhere = "ended_elsewhere"     // left level N for M but ended in K
	cPocket         = "pocket_escape"       // nav's own town-portal escape from a stall
	cNoPathOther    = "no_path_other"       // other nav: no path
	cOther          = "other"
)

type event struct {
	Time time.Time       `json:"time"`
	Msg  string          `json:"msg"`
	What string          `json:"what"`
	Err  string          `json:"err"`
	Area int             `json:"area"`
	From int             `json:"from"`
	Age  *float64        `json:"age"`
	Lvl  json.RawMessage `json:"level"` // a string ("WARN") on most lines, the level id on the pocket-escape line (duplicate key)
}

var (
	reLevelFrom  = regexp.MustCompile(`level (\d+) from (\d+)`)
	reExitTo     = regexp.MustCompile(`^exit to ([^:]+):`)
	reRoute      = regexp.MustCompile(`^no route from .*?\((\d+)\) to .*?\((\d+)\)`)
	reLeft       = regexp.MustCompile(`left level (\d+) for (\d+) but ended in (\d+)`)
	reEscaped    = regexp.MustCompile(`escaped from level (\d+) to (\d+)`)
	reWalkingOut = regexp.MustCompile(`walking out to level (\d+)`)
)

// failure is one parsed nav transition failure.
type failure struct {
	T        time.Time
	From, To int
	Class    string
	Kind     string
	Came     int // the level the hero came from before the From level (approach side proxy)
	ToName   string
}

// classify turns an "action failed" err into a failure; ok is false when it is not a transition failure.
// cur is the level the hero stood on (from arrival lines), came the level before it.
func classify(msg string, cur, came int) (f failure, ok bool) {
	f.From, f.Came = cur, came
	switch {
	case reRoute.MatchString(msg):
		m := reRoute.FindStringSubmatch(msg)
		f.From, _ = strconv.Atoi(m[1])
		f.To, _ = strconv.Atoi(m[2])
		f.Class = cNoRoute
		f.Kind = routeKind(f.From, f.To)
		return f, true
	case reExitTo.MatchString(msg) && strings.Contains(msg, "nav:"): // "combat: left the game to survive" is not nav
		m := reExitTo.FindStringSubmatch(msg)
		f.ToName = m[1]
		f.To = areaByName[normName(m[1])]
	default:
		return f, false
	}
	low := msg
	switch {
	case strings.Contains(low, "door_far_side"):
		f.Class = cDoorFarSide
	case strings.Contains(low, "blocked_by_objects"):
		f.Class = cBarrels
	case strings.Contains(low, "cause=cut_off"):
		f.Class = cCutOff
	case strings.Contains(low, "cause=exit_trigger"), strings.Contains(low, "trigger area of an unwanted exit"):
		f.Class = cMouth
	case strings.Contains(low, "already there: empty path"):
		f.Class = cEmptyPath
	case reEscaped.MatchString(low):
		m := reEscaped.FindStringSubmatch(low)
		f.From, _ = strconv.Atoi(m[1])
		f.Class = cPocket
	case reLeft.MatchString(low):
		m := reLeft.FindStringSubmatch(low)
		f.From, _ = strconv.Atoi(m[1])
		f.Class = cEndedElsewhere
	case reWalkingOut.MatchString(low):
		f.Class = cWalkNoChange
	case strings.Contains(low, "no exit to that level"):
		f.Class = cNoExitSeen
		if strings.Contains(low, "nothing new since the last search") {
			f.Class = cNoExitNothing
		}
		if m := reLevelFrom.FindStringSubmatch(low); m != nil {
			f.To, _ = strconv.Atoi(m[1])
			f.From, _ = strconv.Atoi(m[2])
		}
	case strings.Contains(low, "no path"):
		f.Class = cNoPathOther
	default:
		f.Class = cOther
	}
	if m := reLevelFrom.FindStringSubmatch(low); m != nil && f.Class != cNoExitSeen && f.Class != cNoExitNothing {
		// the id pair is still the better From/To when present
		f.To, _ = strconv.Atoi(m[1])
		f.From, _ = strconv.Atoi(m[2])
	}
	f.Kind = exitKind(f)
	return f, true
}

// routeKind: what the missing route is about (the planner knows walk edges only).
func routeKind(from, to int) string {
	if from == 38 || to == 38 {
		return "portal (Tristram)"
	}
	if areaByID[from].Town && actOf(to) != actOf(from) {
		return "boat/act change"
	}
	if areaByID[from].Town || areaByID[to].Town {
		return "town to field (waypoint/portal)"
	}
	return "route (portal/waypoint-only)"
}

// exitKind: the obstacle the evidence shows (the log has no static transition kind).
func exitKind(f failure) string {
	switch f.Class {
	case cDoorFarSide:
		return "door (far side)"
	case cBarrels:
		return "barrels/objects"
	case cMouth:
		return "walk, unwanted-exit trigger"
	case cWalkNoChange:
		return "walk border"
	case cPocket:
		return "town portal escape"
	case cEndedElsewhere:
		return "walk, ended elsewhere"
	case cEmptyPath:
		return "walk, empty path"
	case cCutOff:
		return "walk, cut off"
	}
	if areaByID[f.From].Town || areaByID[f.To].Town {
		return "town edge"
	}
	return "exit (walk/door/stairs)"
}

// incident is a run of consecutive failures of one (from, to, class) in one log.
type incident struct {
	Log      string
	From, To int
	ToName   string
	Class    string
	Kind     string
	Came     int
	Lines    int
	First    time.Time
	Last     time.Time
	End      time.Time // when the hero left From (next arrival elsewhere) or the next incident started; Last if neither
	Resolved bool
	Minutes  float64 // game minutes First..End (the span the hero stayed in this transition's failure); -1 without a clock
	Lost     float64 // game minutes charged to this incident (see chargeEpisodes); -1 without a clock
	Reached  bool    // the hero arrived at To later in the same log
}

type clockPt struct {
	T   time.Time
	Age float64
}

// gameAge converts wall time to game minutes by interpolating the "minute" lines; ok false without a clock.
func gameAge(c []clockPt, t time.Time) (float64, bool) {
	if len(c) < 2 {
		return 0, false
	}
	i := sort.Search(len(c), func(i int) bool { return !c[i].T.Before(t) })
	switch {
	case i == 0:
		return c[0].Age, true
	case i == len(c):
		return c[len(c)-1].Age, true
	}
	a, b := c[i-1], c[i]
	d := b.T.Sub(a.T)
	if d <= 0 {
		return b.Age, true
	}
	return a.Age + (b.Age-a.Age)*float64(t.Sub(a.T))/float64(d), true
}

var (
	pArrival = []byte(`"msg":"arrival"`)
	pMinute  = []byte(`"msg":"minute"`)
	pFailed  = []byte(`"msg":"action failed"`)
	pPocket  = []byte(`escaping by town portal`)
)

// scanLog streams one log and returns its incidents plus the distinct failure lines counted.
func scanLog(r io.Reader, name string) (incs []*incident, lines int, err error) {
	br := bufio.NewReaderSize(r, 1<<20)
	var clock []clockPt
	cur, came := 0, 0
	var open *incident
	var arrivals []struct {
		T    time.Time
		Area int
	}
	closeOpen := func() {
		if open != nil {
			incs = append(incs, open)
			open = nil
		}
	}
	for {
		line, e := br.ReadSlice('\n')
		if e == bufio.ErrBufferFull {
			for e == bufio.ErrBufferFull {
				_, e = br.ReadSlice('\n') // a line over 1 MiB is not one of ours
			}
			if e != nil {
				break
			}
			continue
		}
		if len(line) > 0 && line[0] == '{' {
			switch {
			case bytes.Contains(line, pMinute):
				var ev event
				if json.Unmarshal(line, &ev) == nil && ev.Age != nil {
					clock = append(clock, clockPt{ev.Time, *ev.Age})
					if ev.Area != 0 {
						cur = ev.Area
					}
				}
			case bytes.Contains(line, pArrival):
				var ev event
				if json.Unmarshal(line, &ev) == nil && ev.Area != 0 {
					if ev.From != 0 {
						came = ev.From
					} else if ev.Area != cur {
						came = cur
					}
					cur = ev.Area
					arrivals = append(arrivals, struct {
						T    time.Time
						Area int
					}{ev.Time, ev.Area})
					if open != nil && !open.Resolved && ev.Area != open.From {
						open.End, open.Resolved = ev.Time, true
						closeOpen()
					}
				}
			case bytes.Contains(line, pFailed), bytes.Contains(line, pPocket):
				var ev event
				if json.Unmarshal(line, &ev) != nil {
					break
				}
				var f failure
				var ok bool
				if ev.Msg == "action failed" {
					f, ok = classify(ev.Err, cur, came)
				} else if strings.Contains(ev.Msg, "escaping by town portal") {
					f, ok = failure{From: lvlID(ev.Lvl), Class: cPocket, Kind: "town portal escape", Came: came}, true
					if f.From == 0 {
						f.From = cur
					}
				}
				if !ok {
					break
				}
				f.T = ev.Time
				lines++
				if open != nil && open.From == f.From && open.To == f.To && open.Class == f.Class {
					open.Lines++
					open.Last = f.T
					break
				}
				closeOpen()
				open = &incident{Log: name, From: f.From, To: f.To, ToName: f.ToName, Class: f.Class, Kind: f.Kind, Came: f.Came,
					Lines: 1, First: f.T, Last: f.T}
			}
		}
		if e != nil {
			break
		}
	}
	closeOpen()
	// End of each incident: the next incident's start in the same log (disjoint spans), else the resolution, else Last.
	sort.Slice(incs, func(i, j int) bool { return incs[i].First.Before(incs[j].First) })
	for i, in := range incs {
		if !in.Resolved {
			in.End = in.Last
			// the next arrival away from From after the last failure
			for _, a := range arrivals {
				if a.T.After(in.Last) && a.Area != in.From {
					in.End, in.Resolved = a.T, true
					break
				}
			}
		}
		if i+1 < len(incs) && incs[i+1].First.Before(in.End) {
			in.End = incs[i+1].First
		}
		if in.End.Before(in.Last) {
			in.End = in.Last
		}
		a0, ok0 := gameAge(clock, in.First)
		a1, ok1 := gameAge(clock, in.End)
		in.Minutes, in.Lost = -1, -1
		if ok0 && ok1 {
			in.Minutes = a1 - a0
			in.Lost = in.Minutes
			in.Reached = in.Class == cPocket // an escape has no target to reach
		}
	}
	chargeEpisodes(incs, clock, arrivals)
	return incs, lines, err
}

// episodeGap is the longest quiet stretch (game minutes) between two incidents of one transition that still counts as
// the same stuck episode.
const episodeGap = 30.0

// chargeEpisodes sets Lost. Repeated incidents of one (from, to) in one log form an episode until the hero arrives at
// to or stays away from it for episodeGap game minutes; the episode is charged ONCE, to its first incident, from the
// first failure to the hero's arrival at to (when that comes within episodeGap of the last failure) else to the end
// of the last incident. The other incidents of the episode keep their span in Minutes and get Lost 0, so the sums
// never count a minute twice.
func chargeEpisodes(incs []*incident, clock []clockPt, arrivals []struct {
	T    time.Time
	Area int
}) {
	type ep struct {
		first *incident
		a0    float64
		lastE float64 // game age of the end of the last incident
		lastF time.Time
	}
	open := map[[2]int]*ep{}
	finish := func(e *ep) {
		end := e.lastE
		for _, a := range arrivals {
			if a.T.After(e.first.First) && a.Area == e.first.To {
				if ar, ok := gameAge(clock, a.T); ok && ar-e.lastE <= episodeGap {
					end, e.first.Reached = ar, true
				}
				break
			}
		}
		e.first.Lost = max(end-e.a0, 0)
	}
	for _, in := range incs {
		if in.Minutes < 0 || in.To == 0 || in.Class == cPocket {
			continue
		}
		a0, _ := gameAge(clock, in.First)
		a1, _ := gameAge(clock, in.End)
		k := [2]int{in.From, in.To}
		if e := open[k]; e != nil {
			arrived := false
			for _, a := range arrivals {
				if a.T.After(e.first.First) && a.Area == in.To && a.T.Before(in.First) {
					arrived = true
					break
				}
			}
			if !arrived && a0-e.lastE <= episodeGap {
				in.Lost = 0
				e.lastE, e.lastF = a1, in.End
				continue
			}
			finish(e)
		}
		open[k] = &ep{first: in, a0: a0, lastE: a1, lastF: in.End}
	}
	for _, e := range open {
		finish(e)
	}
}

type row struct {
	From, To    int
	ToName      string
	Kind, Class string
	Incidents   int
	Lines       int
	Logs        map[string]bool
	Mins        []float64
	Spans       []float64
	NoClock     int
	Unresolved  int
	Came        map[int]int
	Last        time.Time
}

func (r *row) total() (t float64) {
	for _, m := range r.Mins {
		t += m
	}
	return
}

func sum(v []float64) (t float64) {
	for _, x := range v {
		t += x
	}
	return
}

func pct(v []float64, p float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[int(p*float64(len(s)-1)+0.5)]
}

func findLogs(args []string) ([]string, error) {
	var out []string
	seen := map[string]bool{} // name+size: the same run copied to two cache dirs counts once
	for _, a := range args {
		err := filepath.WalkDir(a, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() || !strings.HasSuffix(p, ".bot.log") {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return nil
			}
			k := d.Name() + "/" + strconv.FormatInt(st.Size(), 10)
			if seen[k] {
				return nil
			}
			seen[k] = true
			out = append(out, p)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}

func ledgerCmd(args []string) error {
	fs := flag.NewFlagSet("ledger", flag.ExitOnError)
	since := fs.String("since", "", "only logs modified on or after YYYY-MM-DD")
	top := fs.Int("top", 40, "rows in the ranked table")
	jobs := fs.Int("j", 3, "parallel logs")
	fs.Parse(args)
	if fs.NArg() == 0 {
		return errors.New("need a directory or log")
	}
	paths, err := findLogs(fs.Args())
	if err != nil {
		return err
	}
	var cut time.Time
	if *since != "" {
		if cut, err = time.Parse("2006-01-02", *since); err != nil {
			return err
		}
	}
	var mu sync.Mutex
	var all []*incident
	var logsRead, logsWith, lines int
	sem := make(chan struct{}, *jobs)
	var wg sync.WaitGroup
	for _, p := range paths {
		if st, e := os.Stat(p); e != nil || st.ModTime().Before(cut) {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(p string) {
			defer wg.Done()
			defer func() { <-sem }()
			f, e := os.Open(p)
			if e != nil {
				return
			}
			defer f.Close()
			incs, n, _ := scanLog(f, filepath.Base(filepath.Dir(p))+"/"+filepath.Base(p))
			mu.Lock()
			logsRead++
			if len(incs) > 0 {
				logsWith++
			}
			lines += n
			all = append(all, incs...)
			mu.Unlock()
		}(p)
	}
	wg.Wait()
	printLedger(os.Stdout, all, logsRead, logsWith, lines, *top)
	return nil
}

func group(all []*incident, key func(*incident) string) []*row {
	m := map[string]*row{}
	for _, in := range all {
		k := key(in)
		r := m[k]
		if r == nil {
			r = &row{From: in.From, To: in.To, ToName: in.ToName, Kind: in.Kind, Class: in.Class, Logs: map[string]bool{}, Came: map[int]int{}}
			m[k] = r
		}
		r.Incidents++
		r.Lines += in.Lines
		r.Logs[in.Log] = true
		if in.Lost >= 0 {
			r.Mins = append(r.Mins, in.Lost)
			r.Spans = append(r.Spans, in.Minutes)
		} else {
			r.NoClock++
		}
		if !in.Reached {
			r.Unresolved++
		}
		r.Came[in.Came]++
		if in.Last.After(r.Last) {
			r.Last = in.Last
		}
	}
	var rows []*row
	for _, r := range m {
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool {
		if a, b := rows[i].total(), rows[j].total(); a != b {
			return a > b
		}
		return rows[i].Incidents > rows[j].Incidents
	})
	return rows
}

func toLabel(r *row) string {
	if r.To != 0 {
		return areaLabel(r.To)
	}
	if r.ToName != "" {
		return r.ToName
	}
	return "(town portal)"
}

func comeLabel(r *row) string {
	best, n := 0, 0
	for k, v := range r.Came {
		if v > n || v == n && k < best {
			best, n = k, v
		}
	}
	if best == 0 {
		return "-"
	}
	return areaLabel(best)
}

func printLedger(w io.Writer, all []*incident, logsRead, logsWith, lines, top int) {
	var tot float64
	var noClock int
	for _, in := range all {
		if in.Lost >= 0 {
			tot += in.Lost
		} else {
			noClock++
		}
	}
	fmt.Fprintf(w, "logs read: %d, logs with a nav failure: %d, failure lines: %d, incidents: %d (%d without a game clock), game minutes lost in incidents: %.0f (each stuck episode of a transition charged once, from its first failure to the hero's arrival at the target)\n\n",
		logsRead, logsWith, lines, len(all), noClock, tot)
	fmt.Fprintln(w, "### By transition and error class (ranked by game minutes)")
	fmt.Fprintln(w, "\n| # | from | to | kind | error class | incidents | logs | lines | game min lost | median | p90 | span min | never reached | usual approach from | last seen |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
	rows := group(all, func(in *incident) string { return fmt.Sprintf("%d>%d>%s>%s", in.From, in.To, in.ToName, in.Class) })
	for i, r := range rows {
		if i >= top {
			break
		}
		fmt.Fprintf(w, "| %d | %s | %s | %s | %s | %d | %d | %d | %.0f | %.1f | %.1f | %.0f | %d | %s | %s |\n", i+1, areaLabel(r.From), toLabel(r),
			r.Kind, r.Class, r.Incidents, len(r.Logs), r.Lines, r.total(), pct(r.Mins, .5), pct(r.Mins, .9), sum(r.Spans), r.Unresolved, comeLabel(r), r.Last.Format("01-02"))
	}
	fmt.Fprintln(w, "\n### By transition (all error classes)")
	fmt.Fprintln(w, "\n| # | from | to | incidents | logs | game min lost | classes |\n|---|---|---|---|---|---|---|")
	pairRows := group(all, func(in *incident) string { return fmt.Sprintf("%d>%d>%s", in.From, in.To, in.ToName) })
	for i, r := range pairRows {
		if i >= top {
			break
		}
		cls := map[string]int{}
		for _, in := range all {
			if in.From == r.From && in.To == r.To && in.ToName == r.ToName {
				cls[in.Class]++
			}
		}
		var cs []string
		for c, n := range cls {
			cs = append(cs, fmt.Sprintf("%s %d", c, n))
		}
		sort.Strings(cs)
		fmt.Fprintf(w, "| %d | %s | %s | %d | %d | %.0f | %s |\n", i+1, areaLabel(r.From), toLabel(r), r.Incidents, len(r.Logs), r.total(), strings.Join(cs, ", "))
	}
	for _, g := range []struct {
		title string
		key   func(*incident) string
	}{
		{"By error class", func(in *incident) string { return in.Class }},
		{"By kind", func(in *incident) string { return in.Kind }},
		{"By act of the from level", func(in *incident) string { return "act " + itoa(actOf(in.From)) }},
	} {
		fmt.Fprintf(w, "\n### %s\n\n| key | incidents | logs | game min lost | median | never reached |\n|---|---|---|---|---|---|\n", g.title)
		for _, r := range groupNamed(all, g.key) {
			fmt.Fprintf(w, "| %s | %d | %d | %.0f | %.1f | %d |\n", r.name, r.Incidents, len(r.Logs), r.total(), pct(r.Mins, .5), r.Unresolved)
		}
	}
}

type namedRow struct {
	name string
	row
}

func groupNamed(all []*incident, key func(*incident) string) []*namedRow {
	m := map[string]*namedRow{}
	for _, in := range all {
		k := key(in)
		r := m[k]
		if r == nil {
			r = &namedRow{name: k, row: row{Logs: map[string]bool{}}}
			m[k] = r
		}
		r.Incidents++
		r.Logs[in.Log] = true
		if in.Lost >= 0 {
			r.Mins = append(r.Mins, in.Lost)
		}
		if !in.Reached {
			r.Unresolved++
		}
	}
	var out []*namedRow
	for _, r := range m {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].total() > out[j].total() })
	return out
}
