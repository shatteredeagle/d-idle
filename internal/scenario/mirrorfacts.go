package scenario

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MirrorFactsFile is the file a lab dispatcher (tools/labmac.sh, tools/labwin.sh) writes into a mirror that has no .git.
// It carries what git said on the dispatching side at launch time, so the run label basis can be computed there
// (docs/process/run-labels.md, "Mirrors without .git"). It is a statement by the dispatcher, checked against the mirrored
// register files; it is not a signature and the run can rewrite it (residual limits are listed in the doc).
const MirrorFactsFile = "MIRROR_FACTS.json"

// MirrorFacts is the content of MIRROR_FACTS.json.
type MirrorFacts struct {
	Version      int    `json:"version"`
	Commit       string `json:"commit"`
	Clean        bool   `json:"clean"`
	OnMain       bool   `json:"on_main"`
	RegisterHash string `json:"register_hash"`
	// FactsHash is sha256 over "commit|clean|on_main|register_hash": it catches a hand edit of one field, nothing more.
	FactsHash string `json:"facts_hash"`
}

// FactsDigest is the FactsHash of f's other fields.
func (f MirrorFacts) FactsDigest() string {
	s := fmt.Sprintf("%s|%t|%t|%s", f.Commit, f.Clean, f.OnMain, f.RegisterHash)
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// RegisterHash is the digest of the seed register files under root: one "sha256  relpath" line per file of
// data/seeds/heldout.json and data/seeds/heldout.d/*.json, sorted by path, hashed again. A missing register hashes the empty
// list. tools/labmac.sh computes the same value with sha256sum.
func RegisterHash(root string) string {
	files := []string{filepath.Join("data", "seeds", "heldout.json")}
	if g, _ := filepath.Glob(filepath.Join(root, "data", "seeds", "heldout.d", "*.json")); len(g) > 0 {
		for _, p := range g {
			r, _ := filepath.Rel(root, p)
			files = append(files, filepath.ToSlash(r))
		}
	}
	sort.Strings(files)
	var sb strings.Builder
	for _, rel := range files {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		s := sha256.Sum256(b)
		fmt.Fprintf(&sb, "%s  %s\n", hex.EncodeToString(s[:]), filepath.ToSlash(rel))
	}
	h := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(h[:])
}

// FindMirrorRoot walks up from dir to the first directory holding MirrorFactsFile ("" when none).
func FindMirrorRoot(dir string) string {
	d, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(d, MirrorFactsFile)); err == nil {
			return d
		}
		p := filepath.Dir(d)
		if p == d {
			return ""
		}
		d = p
	}
}

// MirrorBasis is what a mirror without .git lets the label basis say.
type MirrorBasis struct {
	Register          []byte // the mirrored register, only when it matches the dispatcher's hash
	TreeClean, OnMain bool
	Commit, Note      string // Note: why the basis is not clean, empty when it is
}

// ReadMirrorBasis reads MIRROR_FACTS.json under root and verifies it against the mirrored register files. Every doubt
// (unreadable, wrong version, edited field, register that differs from the one the dispatcher saw) makes the tree not
// clean and the register empty, with the reason in Note.
func ReadMirrorBasis(root string) MirrorBasis {
	var mb MirrorBasis
	bad := func(f string, a ...any) MirrorBasis {
		mb.TreeClean, mb.OnMain, mb.Register = false, false, nil
		mb.Note = fmt.Sprintf(f, a...)
		return mb
	}
	raw, err := os.ReadFile(filepath.Join(root, MirrorFactsFile))
	if err != nil {
		return bad("%s unreadable", MirrorFactsFile)
	}
	var f MirrorFacts
	if json.Unmarshal(raw, &f) != nil || f.Version != 1 || f.Commit == "" {
		return bad("%s malformed", MirrorFactsFile)
	}
	if f.FactsHash != f.FactsDigest() {
		return bad("%s facts hash does not match its fields", MirrorFactsFile)
	}
	if RegisterHash(root) != f.RegisterHash {
		return bad("the mirrored seed register differs from the one the dispatcher saw")
	}
	mb.Commit = f.Commit
	mb.Register = ReadHeldOut(root)
	mb.TreeClean, mb.OnMain = f.Clean, f.OnMain
	switch {
	case !f.Clean:
		mb.Note = "the dispatching tree was dirty at launch (" + shortCommit(f.Commit) + ")"
	case !f.OnMain:
		mb.Note = "the dispatched commit " + shortCommit(f.Commit) + " is not on origin/main"
	}
	return mb
}

func shortCommit(c string) string {
	if len(c) > 12 {
		return c[:12]
	}
	return c
}
