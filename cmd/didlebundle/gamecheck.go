package main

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

// Game folder validation: the same rules and verdict words as cmd/d2dsetup/check.go (a package main cannot be
// imported, so the logic is repeated over an fs.FS; gamefiles.json is kept equal to d2dsetup's table by a test). It
// never writes: fs.FS has no write side. The one 1.14d hash was taken from the owner's own install (TASK-42, V); one
// pinned hash is the known weak spot (docs/research/standalone-app-2026-11-30.md section 4), hence --ignore-version.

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
	VerdictNotMPQ       = "not_mpq"
	VerdictTooSmall     = "too_small"
	VerdictUnreadable   = "unreadable"
	VerdictProblems     = "problems"
	VerdictWrongVersion = "wrong_version"
	VerdictUnconfirmed  = "unconfirmed"
)

// GameReport is the result of CheckGame. Sub is the one sub folder the files were found in ("" when they are in the
// folder itself): a zip unpacked one level down still works.
type GameReport struct {
	Verdict string
	Summary string // one sentence
	Fix     string // the one thing to do
	Sub     string
	Version string // "1.14d", "mismatch" or "unverified"
	SHA256  string // of Patch_D2.mpq, so a report can name it
}

// Launchable says whether the launcher may start the game with this folder. ignoreVersion lets wrong_version pass (a
// legitimate 1.14d copy from another source may carry another Patch_D2.mpq, U).
func (r GameReport) Launchable(ignoreVersion bool) bool {
	switch r.Verdict {
	case VerdictOK, VerdictUnconfirmed:
		return true
	case VerdictWrongVersion:
		return ignoreVersion
	}
	return false
}

// CheckGame inspects the game folder at the root of fsys.
func CheckGame(fsys fs.FS, t Tables) GameReport {
	r := checkDir(fsys, t)
	switch r.Verdict {
	case VerdictOK, VerdictNoFolder, VerdictUnconfirmed, VerdictWrongVersion:
		return r
	}
	ents, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return r
	}
	var dirs []string
	for _, e := range ents {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) != 1 { // only the one-level-down zip case, never a search
		return r
	}
	sub, err := fs.Sub(fsys, dirs[0])
	if err != nil {
		return r
	}
	if s := checkDir(sub, t); s.Verdict != VerdictResurrected && s.Verdict != VerdictNoFolder {
		s.Sub = dirs[0]
		return s
	}
	return r
}

type fileResult struct {
	spec  FileSpec
	issue string // missing, not_mpq, too_small, unreadable; "" when fine
	msg   string
}

func checkDir(fsys fs.FS, t Tables) GameReport {
	r := GameReport{Version: "unverified"}
	ents, err := fs.ReadDir(fsys, ".")
	if err != nil {
		r.Verdict = VerdictNoFolder
		r.Summary = "Cannot read the game folder (" + reason(err) + ")."
		r.Fix = "Point the launcher at your classic Diablo II folder (the one with the .mpq files) with --game."
		return r
	}
	by := map[string]string{}
	anyMPQ := false
	for _, e := range ents {
		by[strings.ToLower(e.Name())] = e.Name()
		anyMPQ = anyMPQ || strings.HasSuffix(strings.ToLower(e.Name()), ".mpq")
	}
	var bad []fileResult
	for _, f := range t.Files {
		if fr := checkFile(fsys, by, f); fr.issue != "" && f.Required {
			bad = append(bad, fr)
		}
	}
	switch {
	case len(bad) > 0 && !anyMPQ:
		r.Verdict = VerdictResurrected
		r.Summary = "No Diablo II archive (.mpq) files in the folder. This app needs the classic Diablo II Lord of Destruction files, version 1.14d. Diablo II Resurrected files do not work."
		r.Fix = "Point the launcher at the folder of your classic install (the one that has the .mpq files)."
		return r
	case len(bad) > 0:
		names := make([]string, len(bad))
		issue := bad[0].issue
		for i, b := range bad {
			names[i] = b.spec.Name
			if b.issue != issue {
				issue = "mixed"
			}
		}
		r.Summary = "Problems with: " + strings.Join(names, ", ") + ". " + bad[0].msg
		r.Verdict, r.Fix = problemVerdict(issue)
		return r
	}
	r.Version, r.SHA256 = patchVersion(fsys, by, t)
	switch r.Version {
	case "mismatch":
		r.Verdict = VerdictWrongVersion
		r.Summary = "Patch_D2.mpq is not a known 1.14d file. Patch the game to 1.14d and point the launcher at it again."
		r.Fix = "Install the 1.14d patch in your own game; --ignore-version continues at your own risk."
	case "unverified":
		r.Verdict = VerdictUnconfirmed
		r.Summary = "All required game files are present, but the version cannot be confirmed."
		r.Fix = "You may continue; name the fingerprint in a report if the hero behaves strangely."
	default:
		r.Verdict = VerdictOK
		r.Summary = "All required game files are present (1.14d)."
	}
	return r
}

// Headline is the verdict in words for a player; the enum value stays for scripts (--json, tests).
func (r GameReport) Headline() string {
	switch r.Verdict {
	case VerdictOK:
		return "ok"
	case VerdictNoFolder:
		return "no folder"
	case VerdictResurrected:
		return "not a classic Diablo II folder"
	case VerdictMissing, VerdictTooSmall, VerdictNotMPQ, VerdictUnreadable, VerdictProblems:
		return "files missing or damaged"
	case VerdictWrongVersion:
		return "not version 1.14d"
	case VerdictUnconfirmed:
		return "version not confirmed"
	}
	return r.Verdict
}

func problemVerdict(issue string) (string, string) {
	switch issue {
	case "missing":
		return VerdictMissing, "Copy the missing files from your classic Diablo II folder next to the others."
	case "too_small":
		return VerdictTooSmall, "A copy may have stopped half way. Copy the file again."
	case "not_mpq":
		return VerdictNotMPQ, "Copy the original file again; this one is not a Diablo II archive."
	case "unreadable":
		return VerdictUnreadable, "Check the file permissions: the launcher must be able to read the files."
	}
	return VerdictProblems, "Fix the files named above (copy them again from your classic Diablo II folder)."
}

func checkFile(fsys fs.FS, by map[string]string, f FileSpec) fileResult {
	fr := fileResult{spec: f}
	actual, ok := by[strings.ToLower(f.Name)]
	if !ok {
		fr.issue, fr.msg = "missing", f.Name+" is missing ("+f.Why+")."
		return fr
	}
	fh, err := fsys.Open(actual)
	if err != nil {
		fr.issue, fr.msg = "unreadable", actual+" cannot be read ("+reason(err)+")."
		return fr
	}
	defer fh.Close()
	fi, err := fh.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		fr.issue, fr.msg = "unreadable", actual+" is not a readable file."
		return fr
	}
	var head [4]byte
	if _, err := io.ReadFull(fh, head[:]); err != nil || string(head[:3]) != "MPQ" || (head[3] != 0x1a && head[3] != 0x1b) {
		fr.issue, fr.msg = "not_mpq", actual+" is not a Diablo II archive (wrong file header)."
		return fr
	}
	if fi.Size() < f.MinSize {
		fr.issue, fr.msg = "too_small", fmt.Sprintf("%s is only %d bytes: the copy looks incomplete.", actual, fi.Size())
	}
	return fr
}

func patchVersion(fsys fs.FS, by map[string]string, t Tables) (verdict, sum string) {
	name, ok := by["patch_d2.mpq"]
	if !ok {
		return "unverified", ""
	}
	f, err := fsys.Open(name)
	if err != nil {
		return "unverified", ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "unverified", ""
	}
	sum = hex.EncodeToString(h.Sum(nil))
	if len(t.PatchSHA256) == 0 {
		return "unverified", sum
	}
	for _, k := range t.PatchSHA256 {
		if strings.EqualFold(k, sum) {
			return "1.14d", sum
		}
	}
	return "mismatch", sum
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
