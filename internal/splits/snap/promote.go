package snap

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/scenario"
)

// The label of a snapshot promoted from a run that was stopped, not judged (a door snapshot). It is deliberately not
// Earned: the source run is VOID/Unverified, so the entry is mechanics evidence for the door bench and never gate evidence.
const (
	StoppedLabel = "lab-played, earned to the door, run not judged"
	StoppedNote  = "mechanics evidence for the door bench, never gate evidence"
	// StoppedTag is written into the corpus set's run_setup_tags; EarnedSource refuses any set that carries it.
	StoppedTag = "STOPPED-NOT-JUDGED"
)

// EarnedSource is what a gate or earned-chain reader asks of a corpus set before it counts as Earned evidence: a set
// promoted through the stopped-run path is refused.
func EarnedSource(set scenario.HeroSet) error {
	for _, t := range set.RunSetupTags {
		if strings.EqualFold(t, StoppedTag) {
			return fmt.Errorf("hero set %s is %q (%s): not Earned evidence", set.Key, StoppedLabel, StoppedNote)
		}
	}
	return nil
}

var corpusKey = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// resultsDoc is the part of a scenario results.json that Promote reads (V: shape read from a real earned run's file,
// results[].id/class/seed/tags and results[].state.writes_after_start).
type resultsDoc struct {
	Version string `json:"version"`
	Results []struct {
		ID    string   `json:"id"`
		Class string   `json:"class"`
		Seed  int64    `json:"seed"`
		Tags  []string `json:"tags"`
		State *struct {
			Writes *int `json:"writes_after_start"`
		} `json:"state"`
	} `json:"results"`
}

// Promoted is what Promote did.
type Promoted struct {
	From, Key, Dir, Class, Hero, Run string
	Clvl                             int
	SetSHA256                        string
}

// Row is the line for docs/probes/test-characters.md.
func (p Promoted) Row() string {
	return fmt.Sprintf("| %s | %s | played by the bot (EARNED run %s, split snapshot %s), promoted to the hero corpus; no setup write, writes after start 0 | clvl %d, set sha256 %.12s |",
		p.Hero, p.Class, p.Run, p.From, p.Clvl, p.SetSHA256)
}

// Promote copies the snapshot <snapRoot>/<key> into <corpus>/<destKey> so `pre.from_save: <destKey>` resolves it. It
// refuses anything that is not a played hero: the manifest and set.json must say EARNED / lab-played with no gear verb,
// every file must still match its recorded hash, and the results file of the source run must show the EARNED tag, no
// setup tag and `writes_after_start` recorded as 0 (a missing value is refused, not read as zero). Never overwrites,
// never writes inside a git work tree.
func Promote(snapRoot, key, corpus, destKey, resultsPath string) (Promoted, error) {
	return PromoteFrom(snapRoot, key, corpus, destKey, Provenance{Results: resultsPath})
}

// Provenance says where the source run's label and write count are read from: results.json or the run's
// out/ledger.jsonl (for an arm that was stopped, or ended, without a results file). Exactly one is set. The ledger path
// applies the same criteria (Earned label, EARNED setup, no cheated or gear tag, writes_after_start recorded and 0).
//
// Stopped is the second, separate path for a run stopped before a measured event (a door snapshot): the ledger line is
// VOID and Unverified and carries no writes_after_start, so the count is read from the run's cheats file instead
// (Cheats, default <run>.cheats.jsonl beside the ledger or one folder up). See checkStopped.
type Provenance struct {
	Results, Ledger string
	Stopped, Cheats string
}

// PromoteFrom is Promote with the provenance source chosen by the caller.
func PromoteFrom(snapRoot, key, corpus, destKey string, prov Provenance) (Promoted, error) {
	fail := func(f string, a ...any) (Promoted, error) {
		return Promoted{}, fmt.Errorf("promote %s: %s", key, fmt.Sprintf(f, a...))
	}
	if !corpusKey.MatchString(destKey) {
		return fail("corpus key %q: want lower case letters, digits, . - _", destKey)
	}
	if corpus == "" {
		return fail("no hero corpus: set %s or pass -corpus", scenario.HeroCorpusEnv)
	}
	if InRepo(corpus) {
		return fail("corpus %s is inside a git work tree: game files never go in the repo", corpus)
	}
	man, err := ReadManifest(snapRoot, key)
	if err != nil {
		return fail("%v", err)
	}
	set, err := scenario.LoadHeroSet(snapRoot, key)
	if err != nil {
		return fail("%v", err)
	}
	if !strings.EqualFold(man.Label, scenario.SetupEarned) || set.Provenance != scenario.ProvLabPlayed || !strings.EqualFold(set.RunSetup, scenario.SetupEarned) {
		return fail("label %q, provenance %q, setup %q: only an EARNED, lab-played snapshot is promoted", man.Label, set.Provenance, set.RunSetup)
	}
	if len(man.Files) != len(set.Files) {
		return fail("manifest lists %d files, set.json %d", len(man.Files), len(set.Files))
	}
	for i, f := range man.Files {
		if set.Files[i].Name != f.Name || set.Files[i].SHA256 != f.SHA256 {
			return fail("manifest and set.json disagree on %s", f.Name)
		}
		if h, err := sha(filepath.Join(snapRoot, key, f.Name)); err != nil || h != f.SHA256 {
			return fail("%s no longer matches its recorded hash (%v)", f.Name, err)
		}
	}
	var err2 error
	stopped := prov.Stopped != ""
	switch {
	case stopped && (prov.Results != "" || prov.Ledger != ""):
		err2 = fmt.Errorf("-stopped-ledger is its own path: give it without -results or -ledger")
	case stopped:
		err2 = checkStopped(man, prov.Stopped, prov.Cheats)
	case prov.Cheats != "":
		err2 = fmt.Errorf("-cheats belongs to -stopped-ledger only")
	case prov.Results != "" && prov.Ledger != "":
		err2 = fmt.Errorf("give either -results or -ledger, not both")
	case prov.Ledger != "":
		err2 = checkLedger(man, prov.Ledger)
	default:
		err2 = checkRun(man, prov.Results)
	}
	if err2 != nil {
		return fail("%v", err2)
	}
	dir := filepath.Join(corpus, destKey)
	if _, err := os.Stat(dir); err == nil {
		return fail("%s exists already: never overwritten", dir)
	}
	for _, f := range set.Files {
		if err := copyTo(filepath.Join(snapRoot, key, f.Name), filepath.Join(dir, f.Name)); err != nil {
			os.RemoveAll(dir)
			return fail("%v", err)
		}
	}
	set.Key, set.Clvl, set.SourceRun = destKey, man.Clvl, man.Run
	set.Source = fmt.Sprintf("promoted from splits snapshot %s (%s)", key, set.Source)
	if stopped {
		set.Source += fmt.Sprintf("; label %q; %s", StoppedLabel, StoppedNote)
		set.RunSetupTags = []string{scenario.SetupEarned, StoppedTag}
	}
	b, _ := json.MarshalIndent(set, "", " ")
	if err := os.WriteFile(filepath.Join(dir, "set.json"), append(b, '\n'), 0o600); err != nil {
		os.RemoveAll(dir)
		return fail("%v", err)
	}
	// the corpus loader is the judge of the copy: hashes, provenance rule, file names
	tmp, err := os.MkdirTemp("", "promote-check-")
	if err != nil {
		os.RemoveAll(dir)
		return fail("%v", err)
	}
	defer os.RemoveAll(tmp)
	if _, err := scenario.StageHeroSet(corpus, destKey, tmp); err != nil {
		os.RemoveAll(dir)
		return fail("copy does not load from the corpus: %v", err)
	}
	return Promoted{From: key, Key: destKey, Dir: dir, Class: man.Class, Hero: man.Hero, Run: man.Run, Clvl: man.Clvl, SetSHA256: set.SetSHA256()}, nil
}

// checkRun finds the source run in a results file and refuses unless it was EARNED with zero writes after the start.
func checkRun(man Manifest, path string) error {
	if path == "" {
		return fmt.Errorf("the source run's results.json is required (-results): the writes-after-start count is read from it")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var d resultsDoc
	if err := json.Unmarshal(b, &d); err != nil || d.Version != scenario.ResultVersion {
		return fmt.Errorf("%s is not a scenario results file (%v)", path, err)
	}
	for _, r := range d.Results {
		if fmt.Sprintf("%s_%s_%d", r.ID, r.Class, r.Seed) != man.Run {
			continue
		}
		earned := false
		for _, t := range r.Tags {
			switch {
			case strings.EqualFold(t, scenario.SetupEarned):
				earned = true
			case strings.EqualFold(t, scenario.SetupCheated), strings.EqualFold(t, scenario.SetupImpossible), scenario.IsGearTag(t):
				return fmt.Errorf("run %s carries the tag %q: not a played hero", man.Run, t)
			}
		}
		if !earned {
			return fmt.Errorf("run %s is not tagged EARNED (tags %v)", man.Run, r.Tags)
		}
		if r.State == nil || r.State.Writes == nil {
			return fmt.Errorf("run %s records no writes_after_start: refused, not read as 0", man.Run)
		}
		if *r.State.Writes != 0 {
			return fmt.Errorf("run %s has writes after start: %d (CHEATED, never counts)", man.Run, *r.State.Writes)
		}
		return nil
	}
	return fmt.Errorf("run %s is not in %s", man.Run, path)
}

// checkLedger is checkRun's twin for a run that has only out/ledger.jsonl. Every ledger line of the run (scenario,
// class and seed match the snapshot's run id) must be Earned with zero recorded writes after the start; the label is
// the runner's own (run_label), which already folds in the judgment, the registered seed, the clean tree and the
// commit on origin/main. A missing file, a run with no line, an unlabelled old line or an unrecorded count is refused.
func checkLedger(man Manifest, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("the source run's ledger: %v (no ledger, no provenance)", err)
	}
	defer f.Close()
	recs, err := scenario.ReadLedger(f)
	if err != nil {
		return fmt.Errorf("%s: %v", path, err)
	}
	n := 0
	for _, l := range recs {
		if !strings.EqualFold(fmt.Sprintf("%s_%s_%d", l.Scenario, l.Class, l.Seed), man.Run) {
			continue
		}
		n++
		for _, t := range l.SetupTags {
			if strings.EqualFold(t, scenario.SetupCheated) || strings.EqualFold(t, scenario.SetupImpossible) || scenario.IsGearTag(t) {
				return fmt.Errorf("ledger line of %s carries the tag %q: not a played hero", man.Run, t)
			}
		}
		switch {
		case !strings.EqualFold(l.Setup, scenario.SetupEarned):
			return fmt.Errorf("ledger line of %s has setup %q: not EARNED", man.Run, l.Setup)
		case l.WritesN == nil:
			return fmt.Errorf("ledger line of %s records no writes_after_start: refused, not read as 0", man.Run)
		case *l.WritesN != 0:
			return fmt.Errorf("ledger line of %s has writes after start: %d (CHEATED, never counts)", man.Run, *l.WritesN)
		case l.RunLabel != scenario.RunEarned:
			return fmt.Errorf("ledger line of %s has run_label %q, not %s", man.Run, l.RunLabel, scenario.RunEarned)
		case l.BotDirty:
			return fmt.Errorf("ledger line of %s ran on a dirty bot tree", man.Run)
		}
	}
	if n == 0 {
		return fmt.Errorf("run %s is not in the ledger %s", man.Run, path)
	}
	return nil
}

// checkStopped is the stopped-run path. The ledger line is VOID and Unverified by nature, so it is never read as a
// label; what it must show is an EARNED setup on a clean, recorded bot commit. The writes-after-start count comes from
// the run's cheats file: exactly one line of kind runstart and nothing after it (lines before it may only be markers).
func checkStopped(man Manifest, ledger, cheats string) error {
	f, err := os.Open(ledger)
	if err != nil {
		return fmt.Errorf("the source run's ledger: %v (no ledger, no provenance)", err)
	}
	defer f.Close()
	recs, err := scenario.ReadLedger(f)
	if err != nil {
		return fmt.Errorf("%s: %v", ledger, err)
	}
	n := 0
	for _, l := range recs {
		if !strings.EqualFold(fmt.Sprintf("%s_%s_%d", l.Scenario, l.Class, l.Seed), man.Run) {
			continue
		}
		n++
		tags := l.SetupTags
		if len(tags) == 0 {
			return fmt.Errorf("ledger line of %s has no setup_tags: refused", man.Run)
		}
		for _, t := range tags {
			if !strings.EqualFold(t, scenario.SetupEarned) {
				return fmt.Errorf("ledger line of %s carries the tag %q: not a played hero", man.Run, t)
			}
		}
		switch {
		case !strings.EqualFold(l.Setup, scenario.SetupEarned):
			return fmt.Errorf("ledger line of %s has setup %q: not EARNED", man.Run, l.Setup)
		case l.RunLabel == scenario.RunEarned:
			return fmt.Errorf("ledger line of %s is already labelled %s: use -ledger", man.Run, scenario.RunEarned)
		case l.Verdict != "VOID":
			return fmt.Errorf("ledger line of %s has verdict %q: the stopped path is for a VOID run (use -ledger or -results)", man.Run, l.Verdict)
		case l.BotDirty:
			return fmt.Errorf("ledger line of %s ran on a dirty bot tree", man.Run)
		case l.BotCommit == "":
			return fmt.Errorf("ledger line of %s records no bot_commit", man.Run)
		}
	}
	if n == 0 {
		return fmt.Errorf("run %s is not in the ledger %s", man.Run, ledger)
	}
	if cheats == "" {
		for _, d := range []string{filepath.Dir(ledger), filepath.Dir(filepath.Dir(ledger))} {
			p := filepath.Join(d, man.Run+".cheats.jsonl")
			if _, err := os.Stat(p); err == nil {
				cheats = p
				break
			}
		}
		if cheats == "" {
			return fmt.Errorf("no %s.cheats.jsonl beside the ledger (pass -cheats): no cheats file, no write count", man.Run)
		}
	}
	return checkCheatsStopped(man.Run, cheats)
}

func checkCheatsStopped(run, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("the run's cheats file: %v (no cheats file, no write count)", err)
	}
	start := 0
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var e cheat.Entry
		if err := json.Unmarshal(line, &e); err != nil {
			return fmt.Errorf("%s: bad line: %v", path, err)
		}
		switch {
		case start > 0:
			return fmt.Errorf("%s: a %q line after runstart: writes after start (CHEATED, never counts)", path, e.Kind)
		case e.Kind == cheat.KindRunStart:
			if e.Run != "" && !strings.EqualFold(e.Run, run) {
				return fmt.Errorf("%s: runstart is for run %q, not %s", path, e.Run, run)
			}
			start++
		case !e.Kind.IsMarker():
			return fmt.Errorf("%s: a %q write before runstart: not a played hero", path, e.Kind)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if start != 1 {
		return fmt.Errorf("%s: want exactly one runstart line, found %d", path, start)
	}
	return nil
}
