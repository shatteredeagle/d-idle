package main

// Result file and leftovers of the Windows update helper (card winswapfix). The helper (`didle --swap-from`) has no
// console and no log, so a failed swap used to be silent. It now writes .upd/last-swap.json; the next start and
// `didle status` print it. The helper copy of the launcher in the temp folder is removed after the swap and, for
// the ones that survive a kill, at the next launcher start.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/didleupdate"
)

const (
	swapResultName = "last-swap.json"
	helperPrefix   = "didle-swap-"
	// A helper copy younger than this is never touched (its swap may still run); one older than helperHardAge goes
	// even when its pid number is taken again by something else (Windows refuses to delete a running exe anyway).
	helperMinAge  = 10 * time.Minute
	helperHardAge = 24 * time.Hour
)

// swapResult is .upd/last-swap.json, written by the helper process.
type swapResult struct {
	Schema int    `json:"schema"`
	Op     string `json:"op"` // update | rollback
	OK     bool   `json:"ok"`
	Step   string `json:"step"` // lock | swap
	Error  string `json:"error,omitempty"`
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Kept   string `json:"kept,omitempty"` // what is on disk now, in words
	At     string `json:"at"`
}

func swapResultPath(bundle string) string { return didleupdate.StagePath(bundle, swapResultName) }

func (u *updater) writeSwapResult(r swapResult) error {
	r.Schema = 1
	if r.At == "" {
		r.At = u.now().UTC().Format(time.RFC3339)
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := u.fs.MkdirAll(didleupdate.StagePath(u.root)); err != nil {
		return err
	}
	return u.fs.WriteFileSync(swapResultPath(u.root), append(b, '\n'))
}

func (u *updater) clearSwapResult() { _ = u.fs.RemoveAll(swapResultPath(u.root)) }

func (u *updater) now() time.Time {
	if u.d.Now != nil {
		return u.d.Now()
	}
	return time.Now()
}

// keptNote says what the failed swap left, from the error text (a half-done rollback is the one bad case).
func keptNote(err error) string {
	if err != nil && strings.Contains(err.Error(), "rollback incomplete") {
		return "the rollback could not finish; the next start of didle finishes it"
	}
	return "your old version is intact and no data was touched"
}

// lastSwapNotice returns the text for a failed helper swap, or "" when the last one worked or none ran.
func lastSwapNotice(fsys didleupdate.FS, bundle string) string {
	b, err := fsys.ReadFile(swapResultPath(bundle))
	if err != nil {
		return ""
	}
	var r swapResult
	if json.Unmarshal(b, &r) != nil {
		return "didle: the last update helper left a result file that cannot be read (" + swapResultPath(bundle) + "); run didle --clean-update to remove it"
	}
	if r.OK {
		return ""
	}
	what := "update"
	if r.Op == "rollback" {
		what = "rollback"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "didle: the last %s did not finish (%s, step: %s)", what, r.At, r.Step)
	if r.To != "" {
		fmt.Fprintf(&sb, ", %s -> %s", r.From, r.To)
	}
	fmt.Fprintf(&sb, "\ndidle: reason: %s\ndidle: %s.", r.Error, r.Kept)
	if strings.Contains(r.Error, "used by another process") || strings.Contains(r.Error, "Access is denied") {
		sb.WriteString(" Close Explorer windows and anything else open in the didle folder, then run didle --update again.")
	} else {
		sb.WriteString(" Run didle --update to try again.")
	}
	sb.WriteString("\ndidle: to delete the leftovers (staged files, data backup) run didle --clean-update.")
	return sb.String()
}

// printLastSwap writes the notice of a failed helper swap to stderr (stdout stays clean for --json).
func (u *updater) printLastSwap() {
	if n := lastSwapNotice(u.fs, u.root); n != "" {
		fmt.Fprintln(u.errw, n)
	}
}

// helperPID parses the pid in a helper copy's name didle-swap-<pid>[.exe]; it is the pid of the LAUNCHER that
// started the helper, not of the helper itself.
func helperPID(name string) (int, bool) {
	rest, ok := strings.CutPrefix(name, helperPrefix)
	if !ok {
		return 0, false
	}
	rest = strings.TrimSuffix(rest, filepath.Ext(rest))
	pid, err := strconv.Atoi(rest)
	return pid, err == nil && pid > 0
}

// cleanSwapHelpers removes stale helper copies from dir: older than helperMinAge and whose launcher pid is gone, or
// older than helperHardAge. It returns the names it removed. Errors (a copy still running on Windows) are skipped.
func cleanSwapHelpers(dir string, now time.Time, alive func(int) bool) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var gone []string
	for _, e := range ents {
		pid, ok := helperPID(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		age := now.Sub(info.ModTime())
		if age < helperMinAge || (age < helperHardAge && alive(pid)) {
			continue
		}
		if os.Remove(filepath.Join(dir, e.Name())) == nil {
			gone = append(gone, e.Name())
		}
	}
	return gone
}

// isHelperCopy reports whether exe is a helper copy in tmp (the only file the helper may delete itself).
func isHelperCopy(exe, tmp string) bool {
	if tmp == "" {
		return false
	}
	_, ok := helperPID(filepath.Base(exe))
	return ok && sameDir(filepath.Dir(exe), tmp)
}

func sameDir(a, b string) bool {
	ai, err1 := os.Stat(a)
	bi, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(ai, bi)
}
