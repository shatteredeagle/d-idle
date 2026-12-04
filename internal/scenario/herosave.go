package scenario

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Hero save sets (card fromsave). `pre.from_save: <key>` names a set of hero save files in a lab-only corpus that lives
// OUTSIDE the repo (a .d2s is a binary and never committed; tools/ci/check.sh forbids it). The runner copies the set into
// the slot's private state, never the original, and tags the run with the hero's provenance class
// (docs/process/test-heroes.md section 3).

const (
	// HeroCorpusEnv names the directory that holds one subdirectory per key.
	HeroCorpusEnv = "PG_HERO_CORPUS"
	// HeroSetVersion is the format of <corpus>/<key>/set.json.
	HeroSetVersion = "didle.pg-heroset/1"
	// PortCorpus is the portability of a set staged from the corpus: byte-identical to its recorded hash, but never
	// loaded on this d2d build before the run (a refused load makes the run BLOCKED, not green).
	PortCorpus = "corpus"
)

// Provenance classes of docs/process/test-heroes.md section 3.
const (
	ProvPlayedClone = "played-clone"
	ProvLabPlayed   = "lab-played"
	ProvCreated     = "created"
)

// HeroSetFile is one file of a set: Name is relative to the corpus entry and is copied to the same relative name under
// the instance's d2d save folder (cmd/d2scenario d2dSaveDir), so a plain `<hero>.d2s` is what the d2d loads.
type HeroSetFile struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
}

// HeroSet is <corpus>/<key>/set.json.
type HeroSet struct {
	Version string `json:"version"`
	Key     string `json:"key"`
	Class   string `json:"class"`
	Hero    string `json:"hero"` // the character name inside the save
	// Provenance is played-clone, lab-played or created (a created or edited save is CHEATED, mechanics only).
	Provenance string `json:"provenance"`
	Source     string `json:"source,omitempty"` // free text: which backup, run or recipe made it
	// Run, RunSetup and RunSetupTags are the ledger line of the run that produced a lab-played set (its id, setup tag and setup
	// tags). A typed word cannot make a save EARNED: lab-played needs the producing run's line, and a run that went through a
	// gear verb (SETUP-EQUIPPED, any gear_tier tag) can never be the source (review 2026-12-03 F5).
	Run          string        `json:"run,omitempty"`
	RunSetup     string        `json:"run_setup,omitempty"`
	RunSetupTags []string      `json:"run_setup_tags,omitempty"`
	Files        []HeroSetFile `json:"files"`
	// The recipe facts of the saved hero (card officialrows, review 2026-12-04 finding 4), recorded when the set is made so a
	// run can be checked against them: QuestWords maps a quest record ("6") to its 16-bit word, Clvl, Gold (purse), Stats the base
	// attributes (str, dex, vit, ene), Merc the hireling id (0: none, recorded explicitly), Waypoints the waypoint bits, SourceRun the run the
	// save was taken from. ForBoss names the boss the clone was built for: that boss's quest must not be done in it.
	ForBoss    string            `json:"for_boss,omitempty"`
	QuestWords map[string]uint16 `json:"quest_words,omitempty"`
	Clvl       int               `json:"clvl,omitempty"`
	Gold       *int              `json:"gold,omitempty"`
	Stats      map[string]int    `json:"stats,omitempty"`
	Merc       *int              `json:"merc,omitempty"`
	Waypoints  []int             `json:"waypoints,omitempty"`
	SourceRun  string            `json:"source_run,omitempty"`
}

// QuestWordMap returns QuestWords keyed by record number.
func (s HeroSet) QuestWordMap() (map[int]uint16, error) {
	out := map[int]uint16{}
	for k, w := range s.QuestWords {
		n, err := strconv.Atoi(k)
		if err != nil || n < 0 || n > 47 {
			return nil, fmt.Errorf("quest_words key %q: a quest record 0 to 47", k)
		}
		out[n] = w
	}
	return out, nil
}

// checkRecipe refuses a clone built for a boss whose quest is already done in it: the held-out boss would never be alive as a
// quest boss (review finding 4, the Sorceress clone that had already killed Andariel).
func (s HeroSet) checkRecipe() error {
	q, err := s.QuestWordMap()
	if err != nil {
		return err
	}
	if s.ForBoss == "" {
		return nil
	}
	b, ok := BossQuests()[strings.ToLower(s.ForBoss)]
	if !ok {
		return fmt.Errorf("for_boss %q has no quest word in internal/scenario/bossquests.json", s.ForBoss)
	}
	w, known := q[b.Record]
	if !known {
		return fmt.Errorf("for_boss %s needs quest_words for record %d (a clone for a boss records the boss's quest word)", s.ForBoss, b.Record)
	}
	if w&b.DoneMask == b.DoneMask {
		return fmt.Errorf("the clone was built for %s but its quest record %d is already done (0x%x): the boss is not alive as a quest boss", s.ForBoss, b.Record, w)
	}
	return nil
}

// CheckOfficialRecipe says what an official run still needs recorded in the set (empty: complete).
func (s HeroSet) CheckOfficialRecipe() []string {
	var miss []string
	add := func(ok bool, what string) {
		if !ok {
			miss = append(miss, what)
		}
	}
	add(s.ForBoss != "", "for_boss")
	add(len(s.QuestWords) > 0, "quest_words")
	add(s.Clvl > 0, "clvl")
	add(s.Gold != nil, "gold")
	add(len(s.Stats) > 0, "stats")
	add(s.Merc != nil, "merc (the hireling id, 0 for none)")
	add(s.SourceRun != "", "source_run")
	return miss
}

// ProvenanceSetup maps a provenance class to the setup tag of the run: a played hero is not cheated, a created one is.
func ProvenanceSetup(prov string) (string, error) {
	switch prov {
	case ProvPlayedClone, ProvLabPlayed:
		return SetupEarned, nil
	case ProvSetupEquipped, SetupEquipped:
		// a save that went through a gear verb: never EARNED, never in the earned chain (earned.go)
		return SetupEquipped, nil
	case ProvCreated, SetupCheated:
		return SetupCheated, nil
	case SetupImpossible:
		return SetupImpossible, nil
	}
	return "", fmt.Errorf("unknown provenance class %q (played-clone, lab-played, created, setup-equipped, CHEATED, IMPOSSIBLE)", prov)
}

// HeroSetDir is where the key sits under the corpus.
func HeroSetDir(corpus, key string) string { return filepath.Join(corpus, key) }

// CorpusFromEnv returns the corpus directory or an error naming the variable.
func CorpusFromEnv() (string, error) {
	d := os.Getenv(HeroCorpusEnv)
	if d == "" {
		return "", fmt.Errorf("pre.from_save needs a hero corpus outside the repo: set %s", HeroCorpusEnv)
	}
	return d, nil
}

// LoadHeroSet reads and validates one set. A missing key is an error naming the key and the path.
func LoadHeroSet(corpus, key string) (HeroSet, error) {
	if !validID(key) {
		return HeroSet{}, fmt.Errorf("from_save key %q: not a valid id", key)
	}
	p := filepath.Join(HeroSetDir(corpus, key), "set.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return HeroSet{}, fmt.Errorf("no hero save set %q at %s: %w", key, p, err)
	}
	var s HeroSet
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return HeroSet{}, fmt.Errorf("hero save set %q (%s): %w", key, p, err)
	}
	if s.Version != HeroSetVersion || s.Key != key || s.Hero == "" || len(s.Files) == 0 {
		return HeroSet{}, fmt.Errorf("hero save set %q (%s): version %s, key %q, hero and files are required", key, p, HeroSetVersion, key)
	}
	if _, err := ClassIndex(s.Class); err != nil {
		return HeroSet{}, fmt.Errorf("hero save set %q: %w", key, err)
	}
	if _, err := ProvenanceSetup(s.Provenance); err != nil {
		return HeroSet{}, fmt.Errorf("hero save set %q: %w", key, err)
	}
	if err := s.checkLabPlayed(); err != nil {
		return HeroSet{}, fmt.Errorf("hero save set %q: %w", key, err)
	}
	if err := s.checkRecipe(); err != nil {
		return HeroSet{}, fmt.Errorf("hero save set %q: %w", key, err)
	}
	for _, f := range s.Files {
		if f.Name == "" || filepath.IsAbs(f.Name) || strings.Contains(f.Name, "..") || len(f.SHA256) != 64 {
			return HeroSet{}, fmt.Errorf("hero save set %q: file %+v: a relative name without .. and a sha256 are required", key, f)
		}
	}
	return s, nil
}

// checkLabPlayed refuses a lab-played set that cannot show an EARNED producing run, or whose run or tags name a gear verb.
func (s HeroSet) checkLabPlayed() error {
	if s.Provenance == ProvLabPlayed && (s.Run == "" || !strings.EqualFold(s.RunSetup, SetupEarned)) {
		return fmt.Errorf("lab-played needs run and run_setup EARNED (the ledger line of the producing run), got run %q setup %q", s.Run, s.RunSetup)
	}
	if s.Provenance != ProvLabPlayed && s.Provenance != ProvPlayedClone {
		return nil
	}
	for _, t := range append([]string{s.RunSetup}, s.RunSetupTags...) {
		if IsGearTag(t) {
			return fmt.Errorf("provenance %s but the producing run carries %q: a save that went through a gear verb is setup-equipped, never EARNED", s.Provenance, t)
		}
	}
	return nil
}

// SetSHA256 is one hash over the set (sorted names and file hashes), recorded in the result and the ledger.
func (s HeroSet) SetSHA256() string {
	var lines []string
	for _, f := range s.Files {
		lines = append(lines, f.Name+" "+f.SHA256)
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

// StagedSave is what the run record keeps about a staged set.
type StagedSave struct {
	Key, Provenance, Setup, SHA256, Hero, Class string
}

// StageHeroSet verifies every file against its recorded hash and copies it into destDir (the slot's private data
// directory). The original is only read; a destination inside the corpus entry is refused.
func StageHeroSet(corpus, key, destDir string) (StagedSave, error) {
	s, err := LoadHeroSet(corpus, key)
	if err != nil {
		return StagedSave{}, err
	}
	setup, _ := ProvenanceSetup(s.Provenance)
	src := HeroSetDir(corpus, key)
	if a, b := absPath(src), absPath(destDir); b == a || strings.HasPrefix(b+string(filepath.Separator), a+string(filepath.Separator)) {
		return StagedSave{}, fmt.Errorf("hero save set %q: destination %s is inside the corpus entry %s: the original is never the working copy", key, destDir, src)
	}
	for _, f := range s.Files { // verify all before writing any
		got, err := fileSHA(filepath.Join(src, f.Name))
		if err != nil {
			return StagedSave{}, fmt.Errorf("hero save set %q: %w", key, err)
		}
		if got != f.SHA256 {
			return StagedSave{}, fmt.Errorf("hero save set %q: %s has sha256 %s, set.json says %s: the corpus file changed", key, f.Name, got, f.SHA256)
		}
	}
	for _, f := range s.Files {
		dst := filepath.Join(destDir, f.Name)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return StagedSave{}, err
		}
		if err := copyFile(filepath.Join(src, f.Name), dst); err != nil {
			return StagedSave{}, fmt.Errorf("hero save set %q: %w", key, err)
		}
	}
	return StagedSave{Key: key, Provenance: s.Provenance, Setup: setup, SHA256: s.SetSHA256(), Hero: s.Hero, Class: s.Class}, nil
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return filepath.Clean(a)
	}
	return filepath.Clean(p)
}

func fileSHA(p string) (string, error) {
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

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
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

// ApplyStaged records the staged set on the result: the hero's own setup tag replaces the static one BuildSetup guessed
// (EARNED for a played hero, CHEATED for a created one), plus the key, a run id built from the set hash and the
// portability.
func ApplyStaged(res *Result, st StagedSave) {
	tags := []string{st.Setup}
	if st.Setup == SetupEarned && SetupTag(res.Tags) == SetupEquipped {
		// a staged gear run: an EARNED save that BuildSetup re-kitted with a whole tier keeps SETUP-EQUIPPED (never EARNED)
		tags = []string{SetupEquipped}
	}
	for _, t := range res.Tags {
		if t != SetupEarned && t != SetupEquipped && t != SetupCheated && t != SetupImpossible && t != "SETUP-only" {
			tags = append(tags, t)
		}
	}
	res.Tags = tags
	res.FromSave, res.SavePort = st.Key, PortCorpus
	res.SaveRun = fmt.Sprintf("corpus:%s@%s", st.Key, st.SHA256[:12])
	res.SaveSHA256, res.SaveProv = st.SHA256, st.Provenance
}
