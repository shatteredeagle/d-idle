package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/sweep"
)

// d2scenario sweep: the standing route sweeps (card sweepnight, docs/process/route-sweeps.md). The segments are data
// (data/sweeps), a row per segment and class is generated, every (segment, class, seed) is one `d2scenario run` child with its
// own output dir, and the runner (not a person) judges it: goal line seen = done, else the failure class from the bot log.

const sweepUsage = `usage: d2scenario sweep COMMAND [flags]
  check                                  cross-check data/sweeps against the quest board, questspec, campaign, Act 2 plan, areas and waypoints
  coverage-md [-out FILE]                render the coverage matrix page (docs/research/route-coverage-2026-12-04.md)
  gen -out DIR [-id ..] [-class ..] [-seeds ..]   write the scenario rows (one file) the run uses
  run -root DIR [-id a1.,a2.den] [-act N] [-class Paladin|Sorceress|all] [-n 20] [-window K] [-seeds 700,701] [-parallel 2]
      [-date D] [-dry-run] [-runner CMD]  run N seeds per segment, resume what a night already did, classify, trend, report
  ingest -root DIR -from OUTDIR [-date D]  classify the results of a plain d2scenario run over generated rows (the Mac lab path: labmac run --sc ROWS run ...)
  classify -segment S -class C -seed N -result R.json -log BOT.log   classify one finished run offline
  report -root DIR [-date D]             re-render the report and the trend of a night from its outcome files
  trend -root DIR                        print the trend file as a table
`

func cmdSweep(args []string, w io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(w, sweepUsage)
		return fmt.Errorf("sweep needs a command")
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "check":
		return sweepCheck(w)
	case "coverage-md":
		return sweepCoverageMD(rest, w)
	case "gen":
		return sweepGen(rest, w)
	case "run":
		return sweepRun(rest, w)
	case "classify":
		return sweepClassify(rest, w)
	case "ingest":
		return sweepIngest(rest, w)
	case "report":
		return sweepReport(rest, w)
	case "trend":
		return sweepTrend(rest, w)
	case "-h", "--help", "help":
		fmt.Fprint(w, sweepUsage)
		return nil
	}
	fmt.Fprint(w, sweepUsage)
	return fmt.Errorf("unknown sweep command %q", cmd)
}

func sweepCheck(w io.Writer) error {
	c, s, err := sweep.Load()
	if err != nil {
		return err
	}
	bad := sweep.Check(c, s)
	for _, b := range bad {
		fmt.Fprintln(w, "sweep check:", b)
	}
	if len(bad) > 0 {
		return exitErr{1, fmt.Sprintf("sweep check: %d problem(s)", len(bad))}
	}
	fmt.Fprintf(w, "sweep check ok: %d quests, %d areas, %d segments\n", len(c.Quests), len(c.Areas), len(s.Segments))
	return nil
}

func sweepCoverageMD(args []string, w io.Writer) error {
	fs := newFlags("sweep coverage-md")
	out := fs.String("out", "", "file to write (default stdout)")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	c, s, err := sweep.Load()
	if err != nil {
		return err
	}
	md := sweep.RenderCoverage(c, s)
	if *out == "" {
		_, err = io.WriteString(w, md)
		return err
	}
	return os.WriteFile(*out, []byte(md), 0o644)
}

// sweepSeeds reads the registered regression seeds (key `sweeps` of data/seeds/heldout.json or a file in data/seeds/heldout.d/).
func sweepSeeds(path string) ([]int64, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	b := scenario.ReadRegister(path)
	var f struct {
		Sweeps struct {
			Seeds []int64 `json:"seeds"`
		} `json:"sweeps"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(f.Sweeps.Seeds) == 0 {
		return nil, fmt.Errorf("%s has no `sweeps` seeds: register them before a run (card sweepnight)", path)
	}
	return f.Sweeps.Seeds, nil
}

// pickWindow takes n seeds starting at window k (k < 0: by the day, so a night's seeds differ from the last night's and the set
// is walked through again after len/n nights). The picked seeds are always distinct.
func pickWindow(all []int64, n, k int, day int) []int64 {
	if n <= 0 || n >= len(all) {
		return append([]int64(nil), all...)
	}
	wins := len(all) / n
	if wins == 0 {
		wins = 1
	}
	if k < 0 {
		k = day % wins
	}
	k %= wins
	return append([]int64(nil), all[k*n:(k+1)*n]...)
}

func parseSeedList(s string) ([]int64, error) {
	var out []int64
	for _, p := range splitList(s) {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("seed %q: %w", p, err)
		}
		out = append(out, n)
	}
	return out, nil
}

func sweepClasses(sg []string, pick string) ([]string, error) {
	switch pick {
	case "", "first":
		return sg[:1], nil
	case "all":
		return sg, nil
	}
	var out []string
	for _, c := range splitList(pick) {
		found := false
		for _, k := range sg {
			if strings.EqualFold(k, c) {
				out, found = append(out, k), true
			}
		}
		if !found {
			return nil, fmt.Errorf("class %q is not in data/sweeps/segments.json classes %v", c, sg)
		}
	}
	return out, nil
}

// sweepRows builds the generated scenario file of the selection.
func sweepRows(segs []sweep.Segment, classes []string, seeds []int64) (scenario.File, error) {
	c, sg, err := sweep.Load()
	if err != nil {
		return scenario.File{}, err
	}
	f := scenario.File{Version: scenario.Version}
	for _, g := range segs {
		if g.Status != "supported" {
			continue
		}
		for _, cl := range classes {
			s, err := g.Scenario(c, sg, cl, seeds)
			if err != nil {
				return f, err
			}
			f.Scenarios = append(f.Scenarios, s)
		}
	}
	return f, nil
}

func writeJSONAtomic(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func sweepGen(args []string, w io.Writer) error {
	fs := newFlags("sweep gen")
	out := fs.String("out", "", "output directory (the rows go to DIR/sweep.json)")
	ids := fs.String("id", "", "segment ids or prefixes ending in '.'")
	act := fs.Int("act", 0, "one act")
	class := fs.String("class", "", "Paladin, Sorceress, a comma list, or all (default: the first class)")
	seeds := fs.String("seeds", "700", "comma list of seeds for the matrix")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("sweep gen: -out DIR is required")
	}
	c, sg, err := sweep.Load()
	_ = c
	if err != nil {
		return err
	}
	cls, err := sweepClasses(sg.Classes, *class)
	if err != nil {
		return err
	}
	sd, err := parseSeedList(*seeds)
	if err != nil {
		return err
	}
	f, err := sweepRows(sg.Select(splitList(*ids), *act), cls, sd)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	if err := writeJSONAtomic(filepath.Join(*out, "sweep.json"), f); err != nil {
		return err
	}
	fmt.Fprintf(w, "sweep gen: %d rows in %s\n", len(f.Scenarios), filepath.Join(*out, "sweep.json"))
	return nil
}

func sweepClassify(args []string, w io.Writer) error {
	fs := newFlags("sweep classify")
	seg := fs.String("segment", "", "segment id")
	class := fs.String("class", "Paladin", "class")
	seed := fs.Int64("seed", 0, "seed")
	resPath := fs.String("result", "", "the run's result json")
	logPath := fs.String("log", "", "the run's bot log")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	c, sg, err := sweep.Load()
	if err != nil {
		return err
	}
	g, ok := sg.Get(*seg)
	if !ok {
		return fmt.Errorf("no segment %q", *seg)
	}
	pat, _ := c.GoalPattern(g)
	in := sweep.Input{Segment: g.ID, Class: *class, Seed: *seed, GoalPattern: pat, StartBy: g.StartBy, BudgetMin: g.Budget.VirtualMin}
	if *resPath != "" {
		r, err := readResult(*resPath)
		if err != nil {
			return err
		}
		in.Result = &r
	}
	if *logPath != "" {
		f, err := os.Open(*logPath)
		if err != nil {
			return err
		}
		defer f.Close()
		in.Log = f
	}
	b, _ := json.MarshalIndent(sweep.Classify(in), "", " ")
	fmt.Fprintf(w, "%s\n", b)
	return nil
}

// ---- run ----

type sweepJob struct {
	seg        sweep.Segment
	class      string
	seed       int64
	sid        string
	dir        string
	goal       *regexp.Regexp
	goalPat    string
	resultFile string
	logFile    string
}

type sweepCfg struct {
	rows, slot string
	runner     []string
	dry        bool
}

func sweepRun(args []string, w io.Writer) error {
	fs := newFlags("sweep run")
	root := fs.String("root", "", "sweep root: DATE/segment/class/sSEED/..., trend.jsonl and alarm.txt live here")
	ids := fs.String("id", "", "segment ids or prefixes ending in '.' (default: every supported segment)")
	act := fs.Int("act", 0, "one act")
	class := fs.String("class", "", "Paladin, Sorceress, a comma list, or all (default: the first class of the segments file)")
	n := fs.Int("n", 20, "seeds per segment (nightly 20, weekly 100)")
	window := fs.Int("window", -1, "which window of n registered seeds (default: by the day)")
	seedsFlag := fs.String("seeds", "", "explicit comma list of seeds (overrides -n and -window)")
	seedFile := fs.String("seeds-file", "data/seeds/heldout.json", "registered seeds file (key sweeps)")
	parallel := fs.Int("parallel", 2, "runs at once (at most 4; each holds one lab slot)")
	date := fs.String("date", time.Now().Format("2006-01-02"), "the night's label")
	dry := fs.Bool("dry-run", false, "print the runs, start nothing")
	runner := fs.String("runner", "", "command that executes `run` flags (default: this binary's run command)")
	slot := fs.String("slot", "tools/d2dslot.sh", "slot wrapper")
	failOnAlarm := fs.Bool("fail-on-alarm", false, "exit 3 when a segment regressed against the last trend row")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *root == "" {
		return fmt.Errorf("sweep run: -root DIR is required")
	}
	c, sg, err := sweep.Load()
	if err != nil {
		return err
	}
	if bad := sweep.Check(c, sg); len(bad) > 0 {
		return fmt.Errorf("sweep data is inconsistent (%d problems, first: %s): run `d2scenario sweep check`", len(bad), bad[0])
	}
	cls, err := sweepClasses(sg.Classes, *class)
	if err != nil {
		return err
	}
	var seeds []int64
	if *seedsFlag != "" {
		if seeds, err = parseSeedList(*seedsFlag); err != nil {
			return err
		}
	} else {
		all, err := sweepSeeds(*seedFile)
		if err != nil {
			return err
		}
		day := int(time.Now().Unix() / 86400)
		if t, err := time.Parse("2006-01-02", *date); err == nil {
			day = int(t.Unix() / 86400)
		}
		seeds = pickWindow(all, *n, *window, day)
	}
	segs := sg.Select(splitList(*ids), *act)
	var unsupported []sweep.Segment
	var todo []sweep.Segment
	for _, g := range segs {
		if g.Status != "supported" {
			unsupported = append(unsupported, g)
			continue
		}
		todo = append(todo, g)
	}
	if len(todo) == 0 {
		return fmt.Errorf("sweep run: no supported segment selected")
	}
	rowsDir := filepath.Join(*root, *date, "rows")
	f, err := sweepRows(todo, cls, seeds)
	if err != nil {
		return err
	}
	cfg := sweepCfg{rows: rowsDir, slot: *slot, dry: *dry}
	if *runner != "" {
		cfg.runner = strings.Fields(*runner)
	} else {
		self, _ := os.Executable()
		cfg.runner = []string{self}
		if !*dry && (os.Getenv("D2BOT_BIN") == "" || os.Getenv("D2D_BIN") == "") {
			return fmt.Errorf("sweep run needs D2BOT_BIN and D2D_BIN in the environment (tools/sweeps/nightly.sh sets them)")
		}
	}
	var jobs []sweepJob
	for _, g := range todo {
		pat, _ := c.GoalPattern(g)
		for _, cl := range cls {
			sid := sweep.ScenarioID(g, cl)
			for _, seed := range seeds {
				r := scenario.Run{ID: sid, Class: cl, Seed: seed}
				j := sweepJob{seg: g, class: cl, seed: seed, sid: sid, goalPat: pat,
					dir: filepath.Join(*root, *date, g.ID, cl, fmt.Sprintf("s%d", seed))}
				j.resultFile = filepath.Join(j.dir, resultName(r))
				j.logFile = filepath.Join(j.dir, strings.TrimSuffix(resultName(r), ".json")+".bot.log")
				if pat != "" {
					j.goal = regexp.MustCompile(pat)
				}
				jobs = append(jobs, j)
			}
		}
	}
	for _, g := range unsupported {
		fmt.Fprintf(w, "sweep: %s is UNSUPPORTED (a finding): %s\n", g.ID, g.Reason)
	}
	if *dry {
		fmt.Fprintf(w, "DRY RUN: %d runs (%d segments x %d classes x %d seeds %v..%v), %d at once, nothing started\n", len(jobs), len(todo), len(cls), len(seeds), seeds[0], seeds[len(seeds)-1], *parallel)
		for _, j := range jobs {
			fmt.Fprintf(w, "  %s %s seed %d -> %s\n", j.seg.ID, j.class, j.seed, j.dir)
		}
		return nil
	}
	if err := os.MkdirAll(rowsDir, 0o755); err != nil {
		return err
	}
	if err := writeJSONAtomic(filepath.Join(rowsDir, "sweep.json"), f); err != nil {
		return err
	}
	if *parallel < 1 {
		*parallel = 1
	}
	if *parallel > scenario.MaxLabSlots {
		*parallel = scenario.MaxLabSlots
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, *parallel)
	for _, j := range jobs {
		if prev, ok := loadOutcome(j.dir); ok && prev.Result != sweep.ClsHarness {
			fmt.Fprintf(w, "sweep: resume: %s %s %d already %s\n", j.seg.ID, j.class, j.seed, prev.Result)
			continue
		}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(j sweepJob) {
			defer wg.Done()
			defer func() { <-sem }()
			o := runSweepJob(ctx, cfg, j)
			if err := writeJSONAtomic(filepath.Join(j.dir, "outcome.json"), o); err != nil {
				fmt.Fprintln(os.Stderr, "sweep:", err)
			}
			mu.Lock()
			fmt.Fprintf(w, "sweep: %s %s %d -> %s %s\n", j.seg.ID, j.class, j.seed, o.Result, o.Detail)
			mu.Unlock()
		}(j)
	}
	wg.Wait()
	if ctx.Err() != nil {
		fmt.Fprintln(w, "sweep: interrupted; the runs done are kept, run again with the same -root and -date to resume")
	}
	alarms, err := finishNight(*root, *date, w)
	if err != nil {
		return err
	}
	if len(alarms) > 0 && *failOnAlarm {
		return exitErr{3, fmt.Sprintf("sweep: %d regression alarm(s)", len(alarms))}
	}
	return nil
}

func loadOutcome(dir string) (sweep.Outcome, bool) {
	var o sweep.Outcome
	if err := readJSON(filepath.Join(dir, "outcome.json"), &o); err != nil {
		return o, false
	}
	return o, true
}

// runSweepJob runs one (segment, class, seed): the `run` child, a watcher on its bot log that stops it the moment the goal
// line appears, a wall cap that makes it VOID, then the classification.
func runSweepJob(ctx context.Context, cfg sweepCfg, j sweepJob) sweep.Outcome {
	_ = os.RemoveAll(j.dir)
	_ = os.MkdirAll(j.dir, 0o755)
	dump := filepath.Join(j.dir, "dump")
	_ = os.MkdirAll(dump, 0o755)
	args := append(append([]string(nil), cfg.runner[1:]...), "run", "-slot", cfg.slot, "-dir", cfg.rows, "-id", j.sid,
		"-class", j.class, "-seed", strconv.FormatInt(j.seed, 10), "-parallel", "1", "-out", j.dir)
	cmd := exec.Command(cfg.runner[0], args...)
	cmd.Env = append(os.Environ(), "D2BOT_NAV_DUMP="+dump, "D2SCEN_SPLIT_CAPTURE=0")
	if lf, err := os.Create(filepath.Join(j.dir, "run.out")); err == nil {
		defer lf.Close()
		cmd.Stdout, cmd.Stderr = lf, lf
	}
	in := sweep.Input{Segment: j.seg.ID, Class: j.class, Seed: j.seed, GoalPattern: j.goalPat, StartBy: j.seg.StartBy, BudgetMin: j.seg.Budget.VirtualMin}
	if err := cmd.Start(); err != nil {
		in.Harness = "runner did not start: " + err.Error()
		return sweep.Classify(in)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var goalStop, wallCut bool
	var once sync.Once
	term := func() { once.Do(func() { _ = cmd.Process.Signal(syscall.SIGTERM) }) }
	wall := time.NewTimer(time.Duration(j.seg.Budget.WallMin+5) * time.Minute)
	defer wall.Stop()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	tail := newLogTail(j.logFile)
	var exit error
loop:
	for {
		select {
		case exit = <-done:
			break loop
		case <-ctx.Done():
			term()
			exit = <-done
			in.Harness = "sweep interrupted"
			break loop
		case <-wall.C:
			wallCut = true
			term()
			select {
			case exit = <-done:
			case <-time.After(90 * time.Second):
				_ = cmd.Process.Kill()
				exit = <-done
			}
			break loop
		case <-tick.C:
			if !goalStop && j.goal != nil && tail.matches(j.goal) {
				goalStop = true
				time.Sleep(3 * time.Second) // let the line's consequences (save, hand-in) land in the log
				term()
			}
		}
	}
	_ = exit
	if j.goal != nil && !goalStop && tail.matches(j.goal) {
		goalStop = true // the goal line was written in the last seconds of the run
	}
	in.GoalStop = goalStop
	if wallCut && !goalStop {
		in.Harness = fmt.Sprintf("wall cap %d min + 5 (the run is VOID, rerun the same seed)", j.seg.Budget.WallMin)
	}
	if r, err := readResult(j.resultFile); err == nil {
		in.Result = &r
	} else if in.Harness == "" && !goalStop {
		in.Harness = "no result written by the run child"
	}
	if f, err := os.Open(j.logFile); err == nil {
		defer f.Close()
		in.Log = f
	}
	dumps, _ := filepath.Glob(filepath.Join(dump, "nav-*.json.gz"))
	sort.Strings(dumps)
	in.DumpFiles = dumps
	o := sweep.Classify(in)
	if o.Log == "" {
		o.Log = j.logFile
	}
	return o
}

// logTail reads a growing bot log and remembers whether a line matched; it only reads what is new.
type logTail struct {
	path string
	off  int64
	hit  bool
}

func newLogTail(p string) *logTail { return &logTail{path: p} }

func (t *logTail) matches(re *regexp.Regexp) bool {
	if t.hit {
		return true
	}
	f, err := os.Open(t.path)
	if err != nil {
		return false
	}
	defer f.Close()
	if _, err := f.Seek(t.off, io.SeekStart); err != nil {
		return false
	}
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil { // a partial last line: read it again on the next poll
			return t.hit
		}
		t.off += int64(len(line))
		if text, ok := sweep.LineText(line); ok && re.MatchString(text) {
			t.hit = true
			return true
		}
	}
}

// finishNight gathers every outcome of the date (earlier partial runs included), writes results.json and report.md, replaces
// the night's rows in trend.jsonl and returns the regression alarms.
func finishNight(root, date string, w io.Writer) ([]string, error) {
	nightDir := filepath.Join(root, date)
	var outs []sweep.Outcome
	files, _ := filepath.Glob(filepath.Join(nightDir, "*", "*", "s*", "outcome.json"))
	sort.Strings(files)
	for _, p := range files {
		var o sweep.Outcome
		if err := readJSON(p, &o); err != nil {
			return nil, err
		}
		outs = append(outs, o)
	}
	if len(outs) == 0 {
		return nil, fmt.Errorf("no outcome files under %s", nightDir)
	}
	if err := writeJSONAtomic(filepath.Join(nightDir, "results.json"), outs); err != nil {
		return nil, err
	}
	commit := os.Getenv("D2LOD_BOT_COMMIT")
	if commit == "" {
		if b, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output(); err == nil {
			commit = strings.TrimSpace(string(b))
		}
	}
	if commit == "" {
		commit = "unknown"
	}
	rows := sweep.Summarize(date, commit, outs)
	trendPath := filepath.Join(root, "trend.jsonl")
	var all []sweep.TrendLine
	if f, err := os.Open(trendPath); err == nil {
		all, err = sweep.ReadTrend(f)
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	var prev []sweep.TrendLine
	for _, t := range all {
		if t.Date != date {
			prev = append(prev, t)
		}
	}
	next := append(append([]sweep.TrendLine(nil), prev...), rows...)
	var sb strings.Builder
	if err := sweep.WriteTrend(&sb, next); err != nil {
		return nil, err
	}
	if err := os.WriteFile(trendPath+".tmp", []byte(sb.String()), 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(trendPath+".tmp", trendPath); err != nil {
		return nil, err
	}
	report := sweep.RenderReport(date, commit, rows, prev, outs)
	if err := os.WriteFile(filepath.Join(nightDir, "report.md"), []byte(report), 0o644); err != nil {
		return nil, err
	}
	alarms := sweep.Alarms(prev, rows)
	if len(alarms) > 0 {
		var ab strings.Builder
		for _, a := range alarms {
			ab.WriteString("SWEEP ALARM " + date + " " + a + "\n")
		}
		fmt.Fprint(w, ab.String())
		af, err := os.OpenFile(filepath.Join(root, "alarm.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = af.WriteString(ab.String())
			af.Close()
		}
	}
	tot, done, void := 0, 0, 0
	for _, r := range rows {
		tot += r.N
		done += r.Done
		void += r.Void
	}
	fmt.Fprintf(w, "sweep %s: %d of %d judged runs reached the goal (%d void); report %s\n", date, done, tot, void, filepath.Join(nightDir, "report.md"))
	return alarms, nil
}

func sweepReport(args []string, w io.Writer) error {
	fs := newFlags("sweep report")
	root := fs.String("root", "", "sweep root")
	date := fs.String("date", time.Now().Format("2006-01-02"), "the night")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *root == "" {
		return fmt.Errorf("sweep report: -root DIR is required")
	}
	_, err := finishNight(*root, *date, w)
	return err
}

func sweepTrend(args []string, w io.Writer) error {
	fs := newFlags("sweep trend")
	root := fs.String("root", "", "sweep root")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(*root, "trend.jsonl"))
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := sweep.ReadTrend(f)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%-10s %-8s %-18s %-9s %9s %6s %s\n", "DATE", "COMMIT", "SEGMENT", "CLASS", "DONE/N", "RATE", "FAILED")
	for _, r := range rows {
		fmt.Fprintf(w, "%-10s %-8s %-18s %-9s %4d/%-4d %5.0f%% %v\n", r.Date, r.Commit, r.Segment, r.Class, r.Done, r.N, 100*r.Rate, r.Failed)
	}
	return nil
}

// sweepIngest classifies what a plain `d2scenario run` wrote for the generated rows (results `sweep.<segment>.<class>_<class>_<seed>.json`
// with their `.bot.log` beside them), so a lab that runs the rows its own way (the Mac minis through tools/labmac.sh) feeds the same
// outcomes, trend and report. A run the runner stopped after the segment's stop split counts as done (its BLOCKED reason names it).
func sweepIngest(args []string, w io.Writer) error {
	fs := newFlags("sweep ingest")
	root := fs.String("root", "", "sweep root")
	from := fs.String("from", "", "the output dir of the plain run (searched recursively)")
	date := fs.String("date", time.Now().Format("2006-01-02"), "the night's label")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *root == "" || *from == "" {
		return fmt.Errorf("sweep ingest: -root and -from are required")
	}
	c, sg, err := sweep.Load()
	if err != nil {
		return err
	}
	n := 0
	err = filepath.WalkDir(*from, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasPrefix(d.Name(), "sweep.") || !strings.HasSuffix(d.Name(), ".json") {
			return err
		}
		r, rerr := readResult(p)
		if rerr != nil || r.Version != scenario.ResultVersion {
			return nil
		}
		for _, g := range sg.Segments {
			if r.ID != sweep.ScenarioID(g, r.Class) {
				continue
			}
			pat, _ := c.GoalPattern(g)
			in := sweep.Input{Segment: g.ID, Class: r.Class, Seed: r.Seed, GoalPattern: pat, StartBy: g.StartBy, BudgetMin: g.Budget.VirtualMin, Result: &r}
			if g.StopSplit != "" && r.Status == scenario.Blocked && strings.Contains(r.Reason, "stopped by request after split "+g.StopSplit) {
				in.GoalStop = true
			}
			logPath := strings.TrimSuffix(p, ".json") + ".bot.log"
			if f, err := os.Open(logPath); err == nil {
				in.Log = f
				defer f.Close()
			}
			o := sweep.Classify(in)
			o.Log = logPath
			dir := filepath.Join(*root, *date, g.ID, r.Class, fmt.Sprintf("s%d", r.Seed))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			if err := writeJSONAtomic(filepath.Join(dir, "outcome.json"), o); err != nil {
				return err
			}
			n++
			fmt.Fprintf(w, "sweep: ingest %s %s %d -> %s %s\n", g.ID, r.Class, r.Seed, o.Result, o.Detail)
			return nil
		}
		return nil
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("sweep ingest: no sweep.* result under %s", *from)
	}
	_, err = finishNight(*root, *date, w)
	return err
}
