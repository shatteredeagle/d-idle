// d2splits compares quest-triggered run splits across runs and manages character snapshots (docs/splits.md).
//
//	d2splits compare [-baseline NAME] [-diff N] [-json] [-label L] NAME=results.json|RUN.bot.log[,...] ...
//	d2splits snapshot -run R -split S -class C -hero H -label L -save DIR [-root DIR] [-clvl N -min N -lag N -seed N -fork H -commit H -resumed R/S]
//	d2splits restore [-root DIR] [-log FILE] KEY INSTANCE SAVEDIR
//	d2splits promote [-root DIR] [-corpus DIR] (-results results.json | -ledger out/ledger.jsonl | -stopped-ledger out/ledger.jsonl [-cheats FILE]) KEY CORPUSKEY
//	d2splits prune [-root DIR] [-keep N] [-days N] [-n]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/splits"
	"d2lod-bot/internal/splits/snap"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "d2splits:", err)
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: d2splits compare|snapshot|restore|promote|prune ... (see the header of cmd/d2splits/main.go)")
	}
	switch args[0] {
	case "compare":
		return cmdCompare(args[1:], w)
	case "snapshot":
		return cmdSnapshot(args[1:], w)
	case "restore":
		return cmdRestore(args[1:], w)
	case "promote":
		return cmdPromote(args[1:], w)
	case "prune":
		return cmdPrune(args[1:], w)
	}
	return fmt.Errorf("unknown command %q", args[0])
}

// coldRoot is where snapshots live: $D2_COLD_DIR/splits (tools/env.sh); never inside the repo.
func coldRoot() string {
	if d := os.Getenv("D2_COLD_DIR"); d != "" {
		return filepath.Join(d, "splits")
	}
	return ""
}

type resultFile struct {
	Version string `json:"version"`
	Results []struct {
		ID       string   `json:"id"`
		Class    string   `json:"class"`
		Seed     int64    `json:"seed"`
		Status   string   `json:"status"`
		Tags     []string `json:"tags"`
		FromSave string   `json:"from_save"`
		SaveRun  string   `json:"save_run"`
		Resumed  string   `json:"resumed_from"`
		Reason   string   `json:"reason"`
	} `json:"results"`
}

// loadSet reads results.json files; the bot log of a result is <id>_<class>_<seed>.bot.log next to the file (the
// convention of `d2scenario acts`). A result without a log is skipped with a note.
func loadSet(name string, files []string, diff int, label string, note io.Writer) (splits.Set, error) {
	set := splits.Set{Name: name}
	for _, f := range files {
		if strings.HasSuffix(f, ".bot.log") { // a run that never wrote a result (stopped by hand): the log alone, label from -label
			r, err := loadLogRun(f, diff, label)
			if err != nil {
				return set, err
			}
			set.Runs = append(set.Runs, r)
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return set, err
		}
		var rf resultFile
		if err := json.Unmarshal(b, &rf); err != nil {
			return set, fmt.Errorf("%s: %w", f, err)
		}
		if rf.Version != "didle.scenario-result/1" {
			return set, fmt.Errorf("%s: version %q is not a scenario results file", f, rf.Version)
		}
		for _, r := range rf.Results {
			lp := filepath.Join(filepath.Dir(f), fmt.Sprintf("%s_%s_%d.bot.log", r.ID, r.Class, r.Seed))
			lf, err := os.Open(lp)
			if err != nil {
				fmt.Fprintf(note, "d2splits: %s: no bot log (skipped)\n", lp)
				continue
			}
			l, err := splits.ParseLog(lf, diff)
			lf.Close()
			if err != nil {
				return set, fmt.Errorf("%s: %w", lp, err)
			}
			resume := r.SaveRun
			if r.Resumed != "" {
				resume = r.Resumed + " (" + r.SaveRun + ")"
			}
			set.Runs = append(set.Runs, splits.Run{Seed: r.Seed, Label: splits.LabelOf(r.Tags), Status: r.Status, Resume: resume, Log: l})
		}
	}
	if len(set.Runs) == 0 {
		return set, fmt.Errorf("set %q: no run with a bot log", name)
	}
	return set, nil
}

// loadLogRun reads a bare bot log named <id>_<class>_<seed>.bot.log; the seed comes from the name, the label from -label.
func loadLogRun(path string, diff int, label string) (splits.Run, error) {
	var seed int64
	base := strings.TrimSuffix(filepath.Base(path), ".bot.log")
	if i := strings.LastIndex(base, "_"); i >= 0 {
		fmt.Sscan(base[i+1:], &seed)
	}
	lf, err := os.Open(path)
	if err != nil {
		return splits.Run{}, err
	}
	defer lf.Close()
	l, err := splits.ParseLog(lf, diff)
	if err != nil {
		return splits.Run{}, fmt.Errorf("%s: %w", path, err)
	}
	return splits.Run{Seed: seed, Label: label, Status: "(no result file)", Log: l}, nil
}

func cmdCompare(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	base := fs.String("baseline", "", "name of the baseline set (default: the first)")
	diff := fs.Int("diff", 0, "difficulty: 0 normal, 1 nightmare, 2 hell")
	asJSON := fs.Bool("json", false, "print the rows as JSON")
	label := fs.String("label", "unlabelled", "run label of bare .bot.log arguments (EARNED, SETUP-EQUIPPED, CHEATED, IMPOSSIBLE); results.json carries its own")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("usage: compare [-baseline NAME] NAME=results.json[,results.json] ...")
	}
	tb, err := splits.Default()
	if err != nil {
		return err
	}
	var sets []splits.Set
	for i, a := range fs.Args() {
		name, list, ok := strings.Cut(a, "=")
		if !ok {
			name, list = fmt.Sprintf("set%d", i+1), a
		}
		s, err := loadSet(name, strings.Split(list, ","), *diff, *label, os.Stderr)
		if err != nil {
			return err
		}
		sets = append(sets, s)
	}
	bi := 0
	if *base != "" {
		bi = -1
		for i, s := range sets {
			if s.Name == *base {
				bi = i
			}
		}
		if bi < 0 {
			return fmt.Errorf("baseline %q is not one of the sets", *base)
		}
	}
	if *asJSON {
		type out struct {
			Set   string       `json:"set"`
			Label string       `json:"label"`
			Rows  []splits.Row `json:"rows"`
		}
		var o []out
		for _, s := range sets {
			o = append(o, out{s.Name, splits.SetLabel(s), splits.Aggregate(tb, s)})
		}
		return json.NewEncoder(w).Encode(o)
	}
	splits.Render(w, tb, sets, bi)
	return nil
}

func cmdSnapshot(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	var m snap.Meta
	root := fs.String("root", coldRoot(), "snapshot root (default $D2_COLD_DIR/splits)")
	save := fs.String("save", "", "the instance's d2d save folder, right after a save point")
	fs.StringVar(&m.Run, "run", "", "run id")
	fs.StringVar(&m.Split, "split", "", "split id")
	fs.StringVar(&m.Class, "class", "", "class name")
	fs.StringVar(&m.Hero, "hero", "", "character name")
	fs.StringVar(&m.Label, "label", "", "label of the source run: EARNED, SETUP-EQUIPPED, CHEATED, IMPOSSIBLE")
	fs.IntVar(&m.Clvl, "clvl", 0, "character level")
	fs.IntVar(&m.GameMin, "min", 0, "game minute of the split")
	fs.IntVar(&m.LagMin, "lag", 0, "game minutes from the split to the save")
	fs.Int64Var(&m.Seed, "seed", 0, "seed of the source run")
	fs.StringVar(&m.ForkPin, "fork", "", "d2d build hash")
	fs.StringVar(&m.BotCommit, "commit", "", "bot commit")
	fs.StringVar(&m.ResumedFrom, "resumed", "", "run/split the source run resumed from")
	logf := fs.String("log", "", "bot log of the run: a split line with saved=true (d2d save verb) means the files are the split state, lag 0")
	diff := fs.Int("diff", 0, "difficulty of the split line in -log")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *logf != "" {
		if err := fromSplitLog(&m, *logf, *diff); err != nil {
			return err
		}
	}
	if *root == "" || *save == "" {
		return fmt.Errorf("snapshot needs -save and a root (-root or D2_COLD_DIR)")
	}
	man, err := snap.Capture(*save, *root, m, time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "snapshot %s: %d file(s), clvl %d, game minute %d, label %s\n", man.Key, len(man.Files), man.Clvl, man.GameMin, man.Label)
	return nil
}

// fromSplitLog reads the split line of m.Split from the bot log. When it says saved=true the snapshot is exact: lag 0,
// and clvl and the game minute come from the line unless given.
func fromSplitLog(m *snap.Meta, path string, diff int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rl, err := splits.ParseLog(f, diff)
	if err != nil {
		return err
	}
	s, ok := rl.Splits[m.Split]
	if !ok {
		return fmt.Errorf("no split %q (difficulty %d) in %s", m.Split, diff, path)
	}
	if s.Saved {
		m.LagMin = 0
		if m.Clvl == 0 {
			m.Clvl = s.Clvl
		}
		if m.GameMin == 0 {
			m.GameMin = s.Min
		}
	}
	return nil
}

func cmdRestore(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	root := fs.String("root", coldRoot(), "snapshot root")
	logp := fs.String("log", "docs/probes/test-characters.md", "provenance log to append to ('' skips)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 3 || *root == "" {
		return fmt.Errorf("usage: restore [-root DIR] [-log FILE] KEY INSTANCE SAVEDIR")
	}
	m, err := snap.Restore(*root, fs.Arg(0), fs.Arg(1), fs.Arg(2), *logp, time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "restored %s (%s, clvl %d, label %s) into %s; start the run with pre.from_save: %s and PG_HERO_CORPUS=%s\n", m.Key, m.Hero, m.Clvl, m.Label, fs.Arg(2), m.Key, *root)
	return nil
}

// cmdPromote copies an EARNED snapshot into the lab hero corpus so pre.from_save: CORPUSKEY resolves it.
func cmdPromote(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("promote", flag.ContinueOnError)
	root := fs.String("root", coldRoot(), "snapshot root")
	corpus := fs.String("corpus", os.Getenv(scenario.HeroCorpusEnv), "hero corpus (default $PG_HERO_CORPUS)")
	results := fs.String("results", "", "results.json of the run the snapshot came from (writes after start and the EARNED tag are read from it)")
	ledger := fs.String("ledger", "", "out/ledger.jsonl of the run, instead of -results (run_label Earned and writes_after_start 0 are read from it)")
	stopped := fs.String("stopped-ledger", "", "out/ledger.jsonl of a run STOPPED before a measured event (door snapshot): a separate path, label \""+snap.StoppedLabel+"\", never gate evidence")
	cheats := fs.String("cheats", "", "with -stopped-ledger: the run's <run>.cheats.jsonl (default: beside the ledger or one folder up)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("usage: promote [-root DIR] [-corpus DIR] -results results.json|-ledger out/ledger.jsonl|-stopped-ledger out/ledger.jsonl [-cheats FILE] KEY CORPUSKEY")
	}
	p, err := snap.PromoteFrom(*root, fs.Arg(0), *corpus, fs.Arg(1), snap.Provenance{Results: *results, Ledger: *ledger, Stopped: *stopped, Cheats: *cheats})
	if err != nil {
		return err
	}
	if *stopped != "" {
		fmt.Fprintf(w, "promoted %s to %s (%s, clvl %d), label: %s\n%s\nuse pre.from_save: %s with PG_HERO_CORPUS=%s\n", p.From, p.Dir, p.Class, p.Clvl, snap.StoppedLabel, snap.StoppedNote, p.Key, *corpus)
		return nil
	}
	fmt.Fprintf(w, "promoted %s to %s (%s, clvl %d, EARNED, writes after start 0)\nuse pre.from_save: %s with PG_HERO_CORPUS=%s\nrow for docs/probes/test-characters.md:\n%s\n", p.From, p.Dir, p.Class, p.Clvl, p.Key, *corpus, p.Row())
	return nil
}

func cmdPrune(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("prune", flag.ContinueOnError)
	root := fs.String("root", coldRoot(), "snapshot root")
	keep := fs.Int("keep", 12, "newest snapshots kept per run (0: no limit)")
	days := fs.Int("days", 30, "delete older than this many days (0: no limit)")
	dry := fs.Bool("n", false, "list only")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "" {
		return fmt.Errorf("prune needs -root or D2_COLD_DIR")
	}
	gone, err := snap.Prune(*root, *keep, time.Duration(*days)*24*time.Hour, time.Now(), *dry)
	for _, k := range gone {
		fmt.Fprintln(w, "prune", k)
	}
	return err
}
