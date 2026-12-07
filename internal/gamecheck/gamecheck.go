// Package gamecheck answers, in plain words, whether a folder holds the classic Diablo II 1.14d game files. It is the
// library twin of cmd/d2dsetup/check.go and cmd/didlebundle/gamecheck.go (a package main cannot be imported); the file
// table is a copy kept equal to cmd/d2dsetup/tables.json by a test. It never writes and never reports a path.
package gamecheck

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

//go:embed gamefiles.json
var gamefilesJSON []byte

type FileSpec struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	MinSize  int64  `json:"min_size"`
	Why      string `json:"why"`
}

type Tables struct {
	Files       []FileSpec `json:"files"`
	PatchSHA256 []string   `json:"patch_sha256"`
}

// LoadTables reads the embedded file table.
func LoadTables() (Tables, error) {
	var t Tables
	if err := json.Unmarshal(gamefilesJSON, &t); err != nil {
		return t, err
	}
	if len(t.Files) == 0 {
		return t, errors.New("gamefiles.json lists no files")
	}
	return t, nil
}

// Verdicts (the words d2dsetup uses).
const (
	VerdictOK           = "ok"
	VerdictNoFolder     = "no_folder"
	VerdictResurrected  = "resurrected"
	VerdictMissing      = "missing"
	VerdictDamaged      = "damaged"
	VerdictWrongVersion = "wrong_version"
	VerdictUnconfirmed  = "unconfirmed"
)

// Problem is one required file that is missing or damaged.
type Problem struct {
	Name  string `json:"name"`
	State string `json:"state"` // missing, damaged
	Why   string `json:"why"`   // what the file is for
}

// Report is the verdict for one folder.
type Report struct {
	Found    bool      `json:"found"`   // a readable folder with Diablo II archives
	Version  string    `json:"version"` // "1.14d", "mismatch" or "unverified"
	Verdict  string    `json:"verdict"`
	Summary  string    `json:"summary"`
	Fix      string    `json:"fix"`
	Problems []Problem `json:"problems"`
}

// Ready says whether the game may be started with this folder (an unconfirmed version still may).
func (r Report) Ready() bool { return r.Verdict == VerdictOK || r.Verdict == VerdictUnconfirmed }

// Check inspects the game folder at the root of fsys.
func Check(fsys fs.FS, t Tables) Report {
	r := Report{Version: "unverified", Problems: []Problem{}}
	ents, err := fs.ReadDir(fsys, ".")
	if err != nil {
		r.Verdict = VerdictNoFolder
		r.Summary = "The game folder cannot be read (" + reason(err) + ")."
		r.Fix = "Set the folder of your classic Diablo II install (the one with the .mpq files)."
		return r
	}
	by := map[string]string{}
	anyMPQ := false
	for _, e := range ents {
		by[strings.ToLower(e.Name())] = e.Name()
		anyMPQ = anyMPQ || strings.HasSuffix(strings.ToLower(e.Name()), ".mpq")
	}
	for _, f := range t.Files {
		if !f.Required {
			continue
		}
		if state, _ := checkFile(fsys, by, f); state != "" {
			r.Problems = append(r.Problems, Problem{Name: f.Name, State: state, Why: f.Why})
		}
	}
	switch {
	case len(r.Problems) > 0 && !anyMPQ:
		r.Verdict = VerdictResurrected
		r.Summary = "No Diablo II archive (.mpq) files in the folder. This app needs the classic Diablo II Lord of Destruction files, version 1.14d. Diablo II Resurrected files do not work."
		r.Fix = "Point the app at the folder of your classic install (the one that has the .mpq files)."
		return r
	case len(r.Problems) > 0:
		r.Found = true
		names := make([]string, len(r.Problems))
		allMissing := true
		for i, p := range r.Problems {
			names[i] = p.Name + " (" + p.State + ")"
			allMissing = allMissing && p.State == "missing"
		}
		r.Summary = "Game files with problems: " + strings.Join(names, ", ") + "."
		if allMissing {
			r.Verdict, r.Fix = VerdictMissing, "Copy the missing files from your classic Diablo II folder next to the others."
		} else {
			r.Verdict, r.Fix = VerdictDamaged, "Copy the named files again from your classic Diablo II folder."
		}
		return r
	}
	r.Found = true
	r.Version = patchVersion(fsys, by, t)
	switch r.Version {
	case "mismatch":
		r.Verdict = VerdictWrongVersion
		r.Summary = "The game files are not version 1.14d. Patch your game to 1.14d and set the folder again."
		r.Fix = "Install the 1.14d patch in your own game."
	case "unverified":
		r.Verdict = VerdictUnconfirmed
		r.Summary = "All required game files are present, but the version cannot be confirmed."
		r.Fix = "You may continue; report it if the hero behaves strangely."
	default:
		r.Verdict = VerdictOK
		r.Summary = "All required game files are present (version 1.14d)."
	}
	return r
}

// checkFile returns the problem state ("" when fine).
func checkFile(fsys fs.FS, by map[string]string, f FileSpec) (state, msg string) {
	actual, ok := by[strings.ToLower(f.Name)]
	if !ok {
		return "missing", f.Name + " is missing"
	}
	fh, err := fsys.Open(actual)
	if err != nil {
		return "damaged", actual + " cannot be read (" + reason(err) + ")"
	}
	defer fh.Close()
	fi, err := fh.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return "damaged", actual + " is not a readable file"
	}
	var head [4]byte
	if _, err := io.ReadFull(fh, head[:]); err != nil || string(head[:3]) != "MPQ" || (head[3] != 0x1a && head[3] != 0x1b) {
		return "damaged", actual + " is not a Diablo II archive"
	}
	if fi.Size() < f.MinSize {
		return "damaged", fmt.Sprintf("%s is only %d bytes: the copy looks incomplete", actual, fi.Size())
	}
	return "", ""
}

func patchVersion(fsys fs.FS, by map[string]string, t Tables) string {
	name, ok := by["patch_d2.mpq"]
	if !ok || len(t.PatchSHA256) == 0 {
		return "unverified"
	}
	f, err := fsys.Open(name)
	if err != nil {
		return "unverified"
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "unverified"
	}
	sum := hex.EncodeToString(h.Sum(nil))
	for _, k := range t.PatchSHA256 {
		if strings.EqualFold(k, sum) {
			return "1.14d"
		}
	}
	return "mismatch"
}

// reason keeps the path out of an error so messages stay short.
func reason(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "not found"
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}
