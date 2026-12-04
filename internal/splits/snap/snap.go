// Package snap keeps a character snapshot per split, so a test can resume the hero at that point (docs/splits.md).
// A snapshot is a hero save set of the lab corpus (internal/scenario HeroSet, `pre.from_save`) plus a manifest, stored
// OUTSIDE the repo under the cold dir. Restore only works on throwaway test characters on hidden instances.
package snap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/scenario"
)

// ManifestVersion is the format of manifest.json.
const ManifestVersion = "didle.splits-snap/1"

// Meta is what the caller knows about the source run at the split.
type Meta struct {
	Run, Split, Class, Hero string
	Clvl, GameMin           int
	// LagMin is the game minutes between the split and the save the files come from (the .d2s is written only on Save and
	// Exit, so a snapshot is the state of the next save point at or after the split, never the split instant).
	LagMin      int
	Label       string // EARNED, SETUP-EQUIPPED, CHEATED or IMPOSSIBLE, the label of the source run
	Seed        int64
	ForkPin     string // the d2d build hash the save was written by
	BotCommit   string
	ResumedFrom string // run/split this source run itself resumed from, "" when it started fresh
}

// File is one captured file.
type File struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
}

// Manifest is <dir>/manifest.json.
type Manifest struct {
	Version    string `json:"version"`
	Key        string `json:"key"`
	Run        string `json:"run"`
	Split      string `json:"split"`
	Class      string `json:"class"`
	Hero       string `json:"hero"`
	Clvl       int    `json:"clvl"`
	GameMin    int    `json:"game_min"`
	LagMin     int    `json:"lag_min"`
	Label      string `json:"label"`
	Seed       int64  `json:"seed"`
	ForkPin    string `json:"fork_pin"`
	BotCommit  string `json:"bot_commit"`
	Resumed    string `json:"resumed_from,omitempty"`
	CapturedAt string `json:"captured_at"`
	Files      []File `json:"files"`
}

var badKey = regexp.MustCompile(`[^a-z0-9._-]+`)

// Key is the corpus key of a run and split.
func Key(run, split string) string {
	return badKey.ReplaceAllString(strings.ToLower(run), "-") + "__" + badKey.ReplaceAllString(strings.ToLower(split), "-")
}

// ProvenanceOf maps a run label to the corpus provenance class: a snapshot inherits the label of its source run.
func ProvenanceOf(label string) (string, error) {
	switch strings.ToUpper(label) {
	case scenario.SetupEarned:
		return scenario.ProvLabPlayed, nil
	case scenario.SetupEquipped:
		return scenario.ProvSetupEquipped, nil
	case scenario.SetupCheated:
		return scenario.SetupCheated, nil
	case scenario.SetupImpossible:
		return scenario.SetupImpossible, nil
	}
	return "", fmt.Errorf("snapshot label %q: want EARNED, SETUP-EQUIPPED, CHEATED or IMPOSSIBLE (a snapshot with no label is refused)", label)
}

// InRepo reports whether dir sits inside a git work tree (snapshots hold game files and never go in the repo).
func InRepo(dir string) bool {
	d, err := filepath.Abs(dir)
	if err != nil {
		return true
	}
	for {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return true
		}
		up := filepath.Dir(d)
		if up == d {
			return false
		}
		d = up
	}
}

func sha(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyTo(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Capture copies every regular file under saveDir (the d2d save folder of the instance: the .d2s, shared stash, mercenary
// and quest state all live in those files) into root/<key>/, writes manifest.json and set.json (a corpus hero set), and
// returns the manifest. The caller must have just seen a save (a Save and Exit or the save point): the files are copied
// as they are. root inside a git work tree is refused.
func Capture(saveDir, root string, m Meta, now time.Time) (Manifest, error) {
	prov, err := ProvenanceOf(m.Label)
	if err != nil {
		return Manifest{}, err
	}
	if m.Run == "" || m.Split == "" || m.Hero == "" || m.Class == "" {
		return Manifest{}, fmt.Errorf("snapshot needs run, split, hero and class")
	}
	if _, err := scenario.ClassIndex(m.Class); err != nil {
		return Manifest{}, err
	}
	if InRepo(root) {
		return Manifest{}, fmt.Errorf("snapshot root %s is inside a git work tree: game files never go in the repo", root)
	}
	key := Key(m.Run, m.Split)
	dir := filepath.Join(root, key)
	if _, err := os.Stat(dir); err == nil {
		return Manifest{}, fmt.Errorf("snapshot %s exists already: never overwritten", dir)
	}
	var files []File
	err = filepath.WalkDir(saveDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(saveDir, p)
		dst := filepath.Join(dir, rel)
		if err := copyTo(p, dst); err != nil {
			return err
		}
		h, err := sha(dst) // the hash of the copy: restore verifies the copy, and the d2d may rewrite the source meanwhile
		files = append(files, File{filepath.ToSlash(rel), h})
		return err
	})
	if err == nil && len(files) == 0 {
		err = fmt.Errorf("no files under %s", saveDir)
	}
	if err != nil {
		os.RemoveAll(dir)
		return Manifest{}, fmt.Errorf("snapshot %s: %w", key, err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	man := Manifest{ManifestVersion, key, m.Run, m.Split, m.Class, m.Hero, m.Clvl, m.GameMin, m.LagMin, strings.ToUpper(m.Label), m.Seed,
		m.ForkPin, m.BotCommit, m.ResumedFrom, now.UTC().Format(time.RFC3339), files}
	hs := scenario.HeroSet{Version: scenario.HeroSetVersion, Key: key, Class: m.Class, Hero: m.Hero, Provenance: prov,
		Source: fmt.Sprintf("splits snapshot %s/%s, clvl %d, game minute %d, label %s", m.Run, m.Split, m.Clvl, m.GameMin, man.Label)}
	if prov == scenario.ProvLabPlayed {
		hs.Run, hs.RunSetup = m.Run, scenario.SetupEarned
	}
	for _, f := range files {
		hs.Files = append(hs.Files, scenario.HeroSetFile{Name: f.Name, SHA256: f.SHA256})
	}
	for name, v := range map[string]any{"manifest.json": man, "set.json": hs} {
		b, _ := json.MarshalIndent(v, "", " ")
		if err := os.WriteFile(filepath.Join(dir, name), append(b, '\n'), 0o600); err != nil {
			os.RemoveAll(dir)
			return Manifest{}, err
		}
	}
	return man, nil
}

// ReadManifest reads <root>/<key>/manifest.json.
func ReadManifest(root, key string) (Manifest, error) {
	var m Manifest
	b, err := os.ReadFile(filepath.Join(root, key, "manifest.json"))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil || m.Version != ManifestVersion {
		return Manifest{}, fmt.Errorf("%s/manifest.json is not a %s manifest", key, ManifestVersion)
	}
	return m, nil
}

// List returns the manifests under root, oldest first. An unreadable entry is skipped.
func List(root string) []Manifest {
	ents, _ := os.ReadDir(root)
	var out []Manifest
	for _, e := range ents {
		b, err := os.ReadFile(filepath.Join(root, e.Name(), "manifest.json"))
		if err != nil {
			continue
		}
		var m Manifest
		if json.Unmarshal(b, &m) == nil && m.Version == ManifestVersion {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CapturedAt < out[j].CapturedAt })
	return out
}

// Prune removes snapshots older than maxAge and, per run, all but the newest keepPerRun. dry only lists. It returns the keys.
func Prune(root string, keepPerRun int, maxAge time.Duration, now time.Time, dry bool) ([]string, error) {
	all := List(root)
	byRun := map[string][]Manifest{}
	for _, m := range all {
		byRun[m.Run] = append(byRun[m.Run], m)
	}
	var gone []string
	for _, ms := range byRun {
		for i, m := range ms { // oldest first
			t, _ := time.Parse(time.RFC3339, m.CapturedAt)
			if (maxAge > 0 && now.Sub(t) > maxAge) || (keepPerRun > 0 && i < len(ms)-keepPerRun) {
				gone = append(gone, m.Key)
			}
		}
	}
	sort.Strings(gone)
	if !dry {
		for _, k := range gone {
			if err := os.RemoveAll(filepath.Join(root, k)); err != nil {
				return gone, err
			}
		}
	}
	return gone, nil
}
