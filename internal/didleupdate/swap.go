package didleupdate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var (
	// ErrSelfTest wraps a failed self-test of the new launcher.
	ErrSelfTest = errors.New("self-test of the new version failed")
	// ErrDelegated: the swap was handed to the helper process (design 7.4).
	ErrDelegated = errors.New("swap handed to the helper process")
	// ErrNoHelper: this platform cannot rename the running launcher and no helper was given.
	ErrNoHelper = errors.New("cannot replace the running launcher and no helper is configured")
	// ErrNothing: no staged update and no previous generation to act on.
	ErrNothing = errors.New("nothing to apply")
)

// Fixed order of the swap: the launcher goes last (design 7.3).
var swapOrder = []string{"d2d", "bin", "licenses", "SOURCE.txt", "VERSION"}

// dataKeep is the small user state copied before a swap (design 7.2); data/
// itself is never replaced, and logs and the patch exe are not copied.
var dataKeep = []string{"didle.json", "save", "watch.token"}

// LauncherName is the launcher file of this OS.
func LauncherName() string {
	if runtime.GOOS == "windows" {
		return "didle.exe"
	}
	return "didle"
}

// Options carries what only the launcher knows. Zero values are usable except SelfTest.
type Options struct {
	// SelfTest runs the new launcher as a child and returns nil on exit 0
	// (RunSelfTest is the real one). Required.
	SelfTest func(bundle, to string) error
	// Helper starts the copy-to-temp helper that performs the swap when the
	// platform cannot rename the running launcher; Apply then returns ErrDelegated.
	Helper func(bundle string) error
	// AsHelper is set in the helper process itself, which is not the launcher file.
	AsHelper bool
	// Launcher overrides LauncherName (tests).
	Launcher string
	// RenameRetries and RetryWait retry a failed rename (Windows scanners and
	// Explorer hold handles, design 7.3). Zero means no retry.
	RenameRetries int
	RetryWait     time.Duration
	Sleep         func(time.Duration) // nil means time.Sleep
}

func (o *Options) launcher() string {
	if o.Launcher != "" {
		return o.Launcher
	}
	return LauncherName()
}

// Result says what happened.
type Result struct {
	From, To string
}

// Apply installs the staged generation .upd/new (READY.json present) at the
// next start. On any failure after the first rename it rolls back and returns
// the error; the old version is then intact and the caller keeps running it.
func Apply(fs FS, bundle string, opt Options) (Result, error) {
	if ok, _ := fs.Exists(journalPath(bundle)); ok {
		return Result{}, errors.New("a swap journal exists: run Recover first")
	}
	ready, err := readReadyFS(fs, bundle)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrNothing, err)
	}
	return swapGeneration(fs, bundle, "new", ready.Version, opt)
}

// Rollback swaps the single kept previous generation back in (design 8).
func Rollback(fs FS, bundle string, opt Options) (Result, error) {
	if ok, _ := fs.Exists(journalPath(bundle)); ok {
		return Result{}, errors.New("a swap journal exists: run Recover first")
	}
	names, err := fs.ReadDir(StagePath(bundle))
	if err != nil {
		return Result{}, err
	}
	for _, n := range names {
		if v, ok := strings.CutPrefix(n, "prev-"); ok {
			return swapGeneration(fs, bundle, n, v, opt)
		}
	}
	return Result{}, fmt.Errorf("%w: no previous version kept", ErrNothing)
}

// swapLauncher is the one place that knows whether the running launcher can be
// replaced in this process (design 7.4). It returns delegated=true when the
// helper was started and the caller must stop.
func swapLauncher(fs FS, bundle string, opt Options) (delegated bool, err error) {
	if opt.AsHelper || fs.Caps().RenameRunning {
		return false, nil
	}
	if opt.Helper == nil {
		return false, ErrNoHelper
	}
	if err := opt.Helper(bundle); err != nil {
		return false, err
	}
	return true, nil
}

func swapGeneration(fs FS, bundle, src, to string, opt Options) (Result, error) {
	if opt.SelfTest == nil {
		return Result{}, errors.New("Options.SelfTest is required")
	}
	if delegated, err := swapLauncher(fs, bundle, opt); err != nil || delegated {
		if err == nil {
			err = ErrDelegated
		}
		return Result{}, err
	}
	from, err := versionOf(fs, filepath.Join(bundle, "VERSION"))
	if err != nil {
		return Result{}, err
	}
	if v, err := versionOf(fs, StagePath(bundle, src, "VERSION")); err != nil || v != to {
		return Result{}, fmt.Errorf("staged VERSION %q does not match %q (%v)", v, to, err)
	}
	j := &Journal{From: from, To: to, Src: src, State: stSwapping}
	for _, name := range append(append([]string{}, swapOrder...), opt.launcher()) {
		it := JournalItem{Name: name}
		it.HadOld, _ = fs.Exists(filepath.Join(bundle, name))
		it.InNew, _ = fs.Exists(StagePath(bundle, src, name))
		if it.HadOld || it.InNew {
			j.Items = append(j.Items, it)
		}
	}
	r := Result{From: from, To: to}
	// leftovers of an earlier failed try
	for _, d := range []string{"old", "failed"} {
		if err := fs.RemoveAll(StagePath(bundle, d)); err != nil {
			return r, err
		}
	}
	if err := fs.MkdirAll(StagePath(bundle, "old")); err != nil {
		return r, err
	}
	if err := writeJournal(fs, bundle, j); err != nil {
		return r, err
	}
	// Data safety copy first: a full disk stops here, before any program moves.
	if err := backupData(fs, bundle, from); err != nil {
		abort(fs, bundle)
		return r, fmt.Errorf("data backup: %w", err)
	}
	for _, it := range j.Items {
		if err := swapItem(fs, bundle, j, it, opt); err != nil {
			return r, failSwap(fs, bundle, j, err)
		}
		j.Done = append(j.Done, it.Name)
		if err := writeJournal(fs, bundle, j); err != nil {
			return r, failSwap(fs, bundle, j, err)
		}
	}
	j.State = stSwapped
	if err := writeJournal(fs, bundle, j); err != nil {
		return r, failSwap(fs, bundle, j, err)
	}
	// Before commit the still-running old process tries the new launcher.
	if err := opt.SelfTest(bundle, to); err != nil {
		return r, failSwap(fs, bundle, j, fmt.Errorf("%w: %v", ErrSelfTest, err))
	}
	j.State = stCommitted
	if err := writeJournal(fs, bundle, j); err != nil {
		return r, failSwap(fs, bundle, j, err)
	}
	return r, finalize(fs, bundle, j)
}

func swapItem(fs FS, bundle string, j *Journal, it JournalItem, opt Options) error {
	live := filepath.Join(bundle, it.Name)
	if it.HadOld {
		if err := renameRetry(fs, live, StagePath(bundle, "old", it.Name), opt); err != nil {
			return err
		}
	}
	if it.InNew {
		return renameRetry(fs, StagePath(bundle, j.Src, it.Name), live, opt)
	}
	return nil
}

func renameRetry(fs FS, from, to string, opt Options) error {
	err := fs.Rename(from, to)
	for i := 0; err != nil && i < opt.RenameRetries; i++ {
		sleep := opt.Sleep
		if sleep == nil {
			sleep = time.Sleep
		}
		sleep(opt.RetryWait)
		err = fs.Rename(from, to)
	}
	return err
}

// failSwap rolls the journal back and returns cause, joined with the rollback
// error if that also failed (the journal stays, so Recover finishes it).
func failSwap(fs FS, bundle string, j *Journal, cause error) error {
	if err := rollbackJournal(fs, bundle, j); err != nil {
		return errors.Join(cause, fmt.Errorf("rollback incomplete, will finish at next start: %w", err))
	}
	return cause
}

func abort(fs FS, bundle string) {
	fs.RemoveAll(StagePath(bundle, "old"))
	fs.RemoveAll(journalPath(bundle))
}

// rollbackJournal puts every item back, deciding from what is on disk (so it
// is safe to repeat after a kill at any point), then drops the journal.
func rollbackJournal(fs FS, bundle string, j *Journal) error {
	if err := fs.MkdirAll(StagePath(bundle, "failed")); err != nil {
		return err
	}
	for i := len(j.Items) - 1; i >= 0; i-- {
		if err := undoItem(fs, bundle, j, j.Items[i]); err != nil {
			return err
		}
	}
	j.State = stRolledBack
	if err := writeJournal(fs, bundle, j); err != nil {
		return err
	}
	if j.Src == "new" { // not retried at every start
		if err := fs.RemoveAll(StagePath(bundle, ReadyName)); err != nil {
			return err
		}
	}
	if err := fs.RemoveAll(StagePath(bundle, "old")); err != nil {
		return err
	}
	return fs.RemoveAll(journalPath(bundle))
}

func undoItem(fs FS, bundle string, j *Journal, it JournalItem) error {
	live := filepath.Join(bundle, it.Name)
	old := StagePath(bundle, "old", it.Name)
	liveOK, err := fs.Exists(live)
	if err != nil {
		return err
	}
	oldOK, err := fs.Exists(old)
	if err != nil {
		return err
	}
	switch {
	case it.HadOld && oldOK:
		// the original is parked; whatever is live now is the new item
		if liveOK {
			if err := parkFailed(fs, bundle, it.Name); err != nil {
				return err
			}
		}
		return fs.Rename(old, live)
	case !it.HadOld && it.InNew && liveOK:
		// a fresh item with no original: live is new if the source no longer has it
		if src, err := fs.Exists(StagePath(bundle, j.Src, it.Name)); err != nil || src {
			return err
		}
		return parkFailed(fs, bundle, it.Name)
	}
	return nil
}

func parkFailed(fs FS, bundle, name string) error {
	dst := StagePath(bundle, "failed", name)
	if err := fs.RemoveAll(dst); err != nil {
		return err
	}
	return fs.Rename(filepath.Join(bundle, name), dst)
}

// finalize completes a commit: drop the source and download, keep ONE previous
// generation as .upd/prev-<from>. Repeatable, so a kill here is finished by Recover.
func finalize(fs FS, bundle string, j *Journal) error {
	if err := fs.RemoveAll(StagePath(bundle, j.Src)); err != nil {
		return err
	}
	if err := fs.RemoveAll(StagePath(bundle, "dl")); err != nil {
		return err
	}
	if j.Src == "new" {
		if err := fs.RemoveAll(StagePath(bundle, ReadyName)); err != nil {
			return err
		}
	}
	keepPrev, keepBak := "prev-"+j.From, "data-backup-"+j.From
	names, err := fs.ReadDir(StagePath(bundle))
	if err != nil {
		return err
	}
	for _, n := range names {
		if (strings.HasPrefix(n, "prev-") && n != keepPrev) || (strings.HasPrefix(n, "data-backup-") && n != keepBak) {
			if err := fs.RemoveAll(StagePath(bundle, n)); err != nil {
				return err
			}
		}
	}
	if ok, _ := fs.Exists(StagePath(bundle, "old")); ok {
		if err := fs.RemoveAll(StagePath(bundle, keepPrev)); err != nil {
			return err
		}
		if err := fs.Rename(StagePath(bundle, "old"), StagePath(bundle, keepPrev)); err != nil {
			return err
		}
	}
	if err := fs.RemoveAll(StagePath(bundle, "failed")); err != nil {
		return err
	}
	return fs.RemoveAll(journalPath(bundle))
}

// Recover finishes an interrupted swap at the next start (design 8): a
// committed journal is cleaned up, anything else is ROLLED BACK. A corrupt
// journal is set aside and treated the same way, assuming every program item
// that has a parked original was swapped. The note is empty when nothing was found.
func Recover(fs FS, bundle string) (note string, err error) {
	j, err := readJournal(fs, bundle)
	if errors.Is(err, ErrJournalCorrupt) {
		j = &Journal{From: "unknown", To: "unknown", Src: "new", State: stSwapping}
		names := append(append([]string{}, swapOrder...), "didle", "didle.exe")
		parked := map[string]bool{}
		for _, n := range names {
			if ok, _ := fs.Exists(StagePath(bundle, "old", n)); ok {
				parked[n] = true
				j.Items = append(j.Items, JournalItem{Name: n, HadOld: true, InNew: true})
			}
		}
		if len(parked) > 0 { // a swap began: an item live with no original and gone from new was installed fresh
			for _, n := range names {
				live, _ := fs.Exists(filepath.Join(bundle, n))
				src, _ := fs.Exists(StagePath(bundle, "new", n))
				if !parked[n] && live && !src {
					j.Items = append(j.Items, JournalItem{Name: n, InNew: true})
				}
			}
		}
		if rerr := fs.Rename(journalPath(bundle), journalPath(bundle)+".corrupt"); rerr != nil {
			return "", errors.Join(err, rerr)
		}
		if err := rollbackJournal(fs, bundle, j); err != nil {
			return "", err
		}
		return "update journal was corrupt; rolled back to the previous version", nil
	}
	if err != nil || j == nil {
		return "", err
	}
	switch j.State {
	case stCommitted:
		note = "finished the update to " + j.To
		err = finalize(fs, bundle, j)
	case stRolledBack:
		err = fs.RemoveAll(journalPath(bundle))
		note = "update to " + j.To + " was rolled back"
	default:
		note = "update to " + j.To + " was interrupted; rolled back to " + j.From
		err = rollbackJournal(fs, bundle, j)
	}
	return note, err
}

// CleanUpdate deletes the whole staging folder (previous generation, backups,
// staged update). It refuses while a journal exists.
func CleanUpdate(fs FS, bundle string) error {
	if ok, _ := fs.Exists(journalPath(bundle)); ok {
		return errors.New("a swap journal exists: run Recover first")
	}
	return fs.RemoveAll(StagePath(bundle))
}

func backupData(fs FS, bundle, from string) error {
	dst := StagePath(bundle, "data-backup-"+from)
	if err := fs.RemoveAll(dst); err != nil {
		return err
	}
	if err := fs.MkdirAll(dst); err != nil {
		return err
	}
	for _, n := range dataKeep {
		src := filepath.Join(bundle, "data", n)
		ok, err := fs.Exists(src)
		if err != nil {
			return err
		}
		if ok {
			if err := fs.CopyTree(src, filepath.Join(dst, n)); err != nil {
				return err
			}
		}
	}
	return nil
}

func versionOf(fs FS, path string) (string, error) {
	b, err := fs.ReadFile(path)
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(first), nil
}

// readReadyFS is ReadReady over the FS (the staging slice reads the real disk).
func readReadyFS(fs FS, bundle string) (Ready, error) {
	b, err := fs.ReadFile(StagePath(bundle, ReadyName))
	if err != nil {
		return Ready{}, err
	}
	var r Ready
	if err := decodeStrict(b, &r); err != nil || r.Version == "" || r.Asset == "" || len(r.ManifestSHA256) != 64 {
		return Ready{}, fmt.Errorf("%s: malformed", ReadyName)
	}
	return r, nil
}

// RunSelfTest runs `<bundle>/<launcher> --selftest-update <to>` with a time
// limit; exit 0 passes. The child never starts the game (design 7.6).
func RunSelfTest(bundle, launcher, to string, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(bundle, launcher), "--selftest-update", to)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(out.String())
		if len(msg) > 300 {
			msg = msg[:300]
		}
		if ctx.Err() != nil {
			return fmt.Errorf("timed out after %s: %s", limit, msg)
		}
		return fmt.Errorf("%v: %s", err, msg)
	}
	return nil
}
