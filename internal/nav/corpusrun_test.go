package nav

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// act1Crossings are the directed Act 1 crossings the offline proof walks: both directions of every hint pair plus the
// camp's gate.
func act1Crossings() [][2]int {
	var out [][2]int
	for _, h := range append([][2]int{{1, 2}}, act1Hints...) {
		out = append(out, h, [2]int{h[1], h[0]})
	}
	return out
}

// actCrossings are the walkable rows of one act's table (the hero walks them; portal and waypoint rows are not walks).
func actCrossings(act int) [][2]int {
	var out [][2]int
	for _, r := range TransitionRows() {
		if r.walkable() && actOfLevel(r.From) == act {
			out = append(out, [2]int{r.From, r.To})
		}
	}
	return out
}

// corpusTally counts crossings per (from, to).
type corpusTally struct {
	runs, arrived int
	fails         map[string]int
}

// runCorpus walks every crossing of list from every entry on every seed under root with cross, in parallel, and returns
// the results. A seed that lacks a level is skipped for that crossing.
func runCorpus(t *testing.T, seeds []*corpusSeed, list [][2]int, cross func(context.Context, *Navigator, int) error) []corpusResult {
	type job struct {
		s     *corpusSeed
		from  int
		to    int
		entry corpusEntry
	}
	var jobs []job
	for _, s := range seeds {
		for _, c := range list {
			w, ok := s.buildWorld(c[0])
			if !ok || w.levels[c[1]] == nil {
				continue
			}
			for _, e := range w.entries(s) {
				if b := fmt.Sprintf("border>%d", c[1]); e.label == fmt.Sprintf("tile>%d", c[1]) || e.label == b || strings.HasPrefix(e.label, b+"#") {
					continue // standing at the gate itself: the crossing is the push alone, not a walk
				}
				jobs = append(jobs, job{s, c[0], c[1], e})
			}
		}
	}
	res := make([]corpusResult, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(1, runtime.GOMAXPROCS(0)))
	for i, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			w, ok := j.s.buildWorld(j.from)
			if !ok {
				res[i] = corpusResult{seed: j.s.name, from: j.from, to: j.to, entry: j.entry.label, skipped: true}
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			r := w.runCrossing(ctx, j.to, j.entry, cross)
			r.seed = j.s.name
			res[i] = r
		}()
	}
	wg.Wait()
	return res
}

// corpusTable prints the per-crossing arrival shares and returns the totals.
func corpusTable(res []corpusResult) (string, int, int) {
	by := map[[2]int]*corpusTally{}
	runs, arrived := 0, 0
	for _, r := range res {
		if r.skipped {
			continue
		}
		k := [2]int{r.from, r.to}
		tl := by[k]
		if tl == nil {
			tl = &corpusTally{fails: map[string]int{}}
			by[k] = tl
		}
		tl.runs++
		runs++
		if r.arrived {
			tl.arrived++
			arrived++
			continue
		}
		tl.fails[failClass(r)]++
	}
	var keys [][2]int
	for k := range by {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i][0] < keys[j][0] || keys[i][0] == keys[j][0] && keys[i][1] < keys[j][1]
	})
	var b strings.Builder
	b.WriteString("| from | to | runs | arrived | share | failures |\n|---|---|---|---|---|---|\n")
	for _, k := range keys {
		tl := by[k]
		var fs []string
		for f, c := range tl.fails {
			fs = append(fs, fmt.Sprintf("%s %d", f, c))
		}
		sort.Strings(fs)
		fmt.Fprintf(&b, "| %d | %d | %d | %d | %.1f%% | %s |\n", k[0], k[1], tl.runs, tl.arrived, 100*float64(tl.arrived)/float64(max(tl.runs, 1)), strings.Join(fs, ", "))
	}
	fmt.Fprintf(&b, "| TOTAL | | %d | %d | %.1f%% | |\n", runs, arrived, 100*float64(arrived)/float64(max(runs, 1)))
	return b.String(), runs, arrived
}

// failClass is the short cause of a crossing that did not arrive.
func failClass(r corpusResult) string {
	if r.err == nil {
		return fmt.Sprintf("ended_in_%d", r.ended)
	}
	e := r.err.Error()
	for _, k := range []string{"door_far_side", "blocked_by_objects", "exit_trigger", "cut_off", "nothing new", "did not change the level",
		"exploring made no progress", "ended in", "arrived elsewhere", "deadline", "timeout", "no path", "no exit"} {
		if strings.Contains(e, k) {
			return strings.ReplaceAll(k, " ", "_")
		}
	}
	return "other"
}

// TestCorpusCrossings is the offline proof over the full raw corpus (NAV_CORPUS=<raw dir>, the worker host's navinfer dumps;
// skipped without it). NAV_CROSS=legacy walks the old ExitTo, anything else the executor. It prints the table and the
// failures (NAV_CORPUS_FAILS=<file>).
func TestCorpusCrossings(t *testing.T) {
	root := os.Getenv("NAV_CORPUS")
	if root == "" {
		t.Skip("NAV_CORPUS not set")
	}
	seeds := corpusSeeds(root)
	if n := os.Getenv("NAV_CORPUS_SEEDS"); n != "" {
		var keep []*corpusSeed
		for _, s := range seeds {
			if strings.Contains(","+n+",", ","+s.name+",") {
				keep = append(keep, s)
			}
		}
		seeds = keep
	}
	list := act1Crossings()
	if a := os.Getenv("NAV_CORPUS_ACT"); a != "" { // 2..5: the walkable rows of that act's table (default 1: the Act 1 hints)
		act, _ := strconv.Atoi(a)
		if _, err := transitionTable(); err != nil {
			t.Fatal(err)
		}
		list = actCrossings(act)
		if os.Getenv("NAV_TABLE") == "default" { // the old state: no rows for Acts 2 to 5, every crossing a default row read off the map
			for k := range table {
				if actOfLevel(k[0]) > 1 {
					delete(table, k)
				}
			}
		}
	}
	if only := os.Getenv("NAV_CORPUS_ONLY"); only != "" {
		var keep [][2]int
		for _, c := range list {
			if strings.Contains(","+only+",", fmt.Sprintf(",%d-%d,", c[0], c[1])) {
				keep = append(keep, c)
			}
		}
		list = keep
	}
	mode := os.Getenv("NAV_CROSS")
	res := runCorpus(t, seeds, list, crossFor(mode))
	tab, runs, arrived := corpusTable(res)
	t.Logf("mode %q, seeds %d\n%s", mode, len(seeds), tab)
	if f := os.Getenv("NAV_CORPUS_FAILS"); f != "" {
		var b strings.Builder
		for _, r := range res {
			if !r.skipped && !r.arrived {
				fmt.Fprintf(&b, "%s\t%d\t%d\t%s\tended %d\t%.0fs\t%v\n", r.seed, r.from, r.to, r.entry, r.ended, r.gameSecs, r.err)
			}
		}
		_ = os.WriteFile(f, []byte(b.String()), 0o644)
	}
	_ = runs
	_ = arrived
}

// crossFor picks the crossing under test.
func crossFor(mode string) func(context.Context, *Navigator, int) error {
	if mode == "legacy" {
		return func(ctx context.Context, n *Navigator, to int) error { return n.exitToLegacy(ctx, to) }
	}
	return func(ctx context.Context, n *Navigator, to int) error { return n.ExitTo(ctx, to) }
}
