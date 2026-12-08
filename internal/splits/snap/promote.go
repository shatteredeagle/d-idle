package snap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"d2lod-bot/internal/scenario"
)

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
	if err := checkRun(man, resultsPath); err != nil {
		return fail("%v", err)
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
