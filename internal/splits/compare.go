package splits

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
)

// RunLog is what the split comparison reads of one bot log: the split lines of one difficulty and the run length.
type RunLog struct {
	Splits map[string]Split // by split id, first line wins
	EndMin int              // minute lines in the log
}

// ParseLog reads the "split" and "minute" lines of a bot log. diff selects the difficulty (0 normal).
func ParseLog(r io.Reader, diff int) (RunLog, error) {
	out := RunLog{Splits: map[string]Split{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		l := sc.Bytes()
		switch {
		case bytes.Contains(l, []byte(`"msg":"minute"`)):
			out.EndMin++
		case bytes.Contains(l, []byte(`"msg":"split"`)):
			var m struct {
				Split
				DMin      int `json:"dmin"`
				DKills    int `json:"dkills"`
				DDeaths   int `json:"ddeaths"`
				DPotions  int `json:"dpotions"`
				DRestarts int `json:"drestarts"`
			}
			if json.Unmarshal(l, &m) != nil || m.Split.ID == "" || m.Split.Diff != diff {
				continue
			}
			s := m.Split
			s.DMin, s.DKills, s.DDeaths, s.DPotions, s.DRestarts = m.DMin, m.DKills, m.DDeaths, m.DPotions, m.DRestarts
			if _, dup := out.Splits[s.ID]; !dup {
				out.Splits[s.ID] = s
			}
		}
	}
	return out, sc.Err()
}

// LabelOf is the run label from the result tags: CHEATED and IMPOSSIBLE win, then SETUP-EQUIPPED (or a gear_tier tag),
// then EARNED; no setup tag at all is "unlabelled".
func LabelOf(tags []string) string {
	has := func(want string) bool {
		for _, t := range tags {
			if t == want || (want == "SETUP-EQUIPPED" && strings.HasPrefix(t, "gear_tier=")) {
				return true
			}
		}
		return false
	}
	for _, l := range []string{"IMPOSSIBLE", "CHEATED", "SETUP-EQUIPPED", "EARNED"} {
		if has(l) {
			return l
		}
	}
	return "unlabelled"
}

// Run is one seed of a set.
type Run struct {
	Seed   int64
	Label  string
	Status string
	Resume string // save_run of the result when the run started from a snapshot or earned save
	Log    RunLog
}

// Cheated: the run's numbers are mechanics evidence only.
func (r Run) Cheated() bool { return r.Label == "CHEATED" || r.Label == "IMPOSSIBLE" }

// Set is the runs that are compared as one column (one scenario, class and build over seeds).
type Set struct {
	Name string
	Runs []Run
}

// Row is the aggregate of one split over the runs of a set.
type Row struct {
	Def                                                    Def
	Reached, Skipped, N                                    int
	Min, DMin, Clvl, Kills, DKills, DDeaths, Potions, Gold int // medians over the runs that reached it
	Restarts                                               int
}

func median(v []int) int {
	if len(v) == 0 {
		return 0
	}
	s := append([]int(nil), v...)
	sort.Ints(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2] + 1) / 2
}

// Aggregate computes the rows of a set in table order. An optional split a run did not reach counts as skipped when a
// later split of the table was reached by that run; any other missing split is just not reached.
func Aggregate(t Table, s Set) []Row {
	rows := make([]Row, len(t.Defs))
	for i, d := range t.Defs {
		rows[i] = Row{Def: d, N: len(s.Runs)}
		var min, dmin, clvl, kills, dk, dd, pot, gold, rs []int
		for _, r := range s.Runs {
			sp, ok := r.Log.Splits[d.ID]
			if !ok {
				for _, later := range t.Defs[i+1:] {
					if _, l := r.Log.Splits[later.ID]; l && d.Optional {
						rows[i].Skipped++
						break
					}
				}
				continue
			}
			rows[i].Reached++
			min, dmin, clvl, kills = append(min, sp.Min), append(dmin, sp.DMin), append(clvl, sp.Clvl), append(kills, sp.Kills)
			dk, dd, pot, gold, rs = append(dk, sp.DKills), append(dd, sp.DDeaths), append(pot, sp.Potions), append(gold, sp.Gold), append(rs, sp.Restarts)
		}
		rows[i].Min, rows[i].DMin, rows[i].Clvl, rows[i].Kills = median(min), median(dmin), median(clvl), median(kills)
		rows[i].DKills, rows[i].DDeaths, rows[i].Potions, rows[i].Gold, rows[i].Restarts = median(dk), median(dd), median(pot), median(gold), median(rs)
	}
	return rows
}

// SetLabel names the labels of a set: "CHEATED" (all), "mixed(CHEATED 1/3)" or the one label.
func SetLabel(s Set) string {
	n, ch := len(s.Runs), 0
	labels := map[string]bool{}
	for _, r := range s.Runs {
		labels[r.Label] = true
		if r.Cheated() {
			ch++
		}
	}
	switch {
	case ch == n && n > 0:
		return "CHEATED (mechanics only)"
	case ch > 0:
		return fmt.Sprintf("mixed, CHEATED %d/%d (mechanics only)", ch, n)
	}
	var ls []string
	for l := range labels {
		ls = append(ls, l)
	}
	sort.Strings(ls)
	return strings.Join(ls, "+")
}

// Render prints one block per set; min is game minutes, the dmin and d-columns are since the previous split, vs_base is
// the minute delta against the same split of set base (-1: none). Medians are over the seeds that reached the split.
func Render(w io.Writer, t Table, sets []Set, base int) {
	var baseRows []Row
	if base >= 0 {
		baseRows = Aggregate(t, sets[base])
	}
	for si, s := range sets {
		resumed := ""
		for _, r := range s.Runs {
			if r.Resume != "" {
				resumed = "  resumed from " + r.Resume
				break
			}
		}
		fmt.Fprintf(w, "%s: %d run(s), label %s%s", s.Name, len(s.Runs), SetLabel(s), resumed)
		if si == base {
			fmt.Fprint(w, "  [baseline]")
		}
		fmt.Fprintln(w)
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "split\tseeds\tmin\tdmin\tvs_base\tclvl\tkills\tdkills\tdeaths_since\tpotions\tgold\trestarts")
		for i, r := range Aggregate(t, s) {
			if r.Reached == 0 {
				word := "-"
				if r.Skipped > 0 {
					word = fmt.Sprintf("skipped (%d/%d)", r.Skipped, r.N)
				}
				fmt.Fprintf(tw, "%s\t0/%d\t%s\n", r.Def.ID, r.N, word)
				continue
			}
			vs := ""
			if base >= 0 && si != base && baseRows[i].Reached > 0 {
				vs = fmt.Sprintf("%+d", r.Min-baseRows[i].Min)
			}
			note := ""
			if r.Skipped > 0 {
				note = fmt.Sprintf(" skip%d", r.Skipped)
			}
			fmt.Fprintf(tw, "%s\t%d/%d%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", r.Def.ID, r.Reached, r.N, note, r.Min, r.DMin, vs, r.Clvl, r.Kills, r.DKills, r.DDeaths, r.Potions, r.Gold, r.Restarts)
		}
		tw.Flush()
		fmt.Fprintln(w)
	}
}
