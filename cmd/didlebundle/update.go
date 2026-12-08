package main

// Self-update of the portable folder, launcher side (design docs/design/standalone-selfupdate-2026-12-01.md, slice 5;
// user guide docs/standalone-update.md). Rules from the user (D4): an update happens only when a person ran
// `didle --update` (or the dashboard button of slice 6). The only network call without a click is the opt-in startup
// CHECK (update_check, default off), which downloads nothing and only prints a line.

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

const (
	envUpdate       = "DIDLE_UPDATE" // "off" disables every outbound update call
	selfTestLimit   = 30 * time.Second
	startupCheckMax = 15 * time.Second
	stateRel        = "update/state.json" // under the data folder
	notEnabled      = "updates are not enabled in this build (no release key is embedded)"
)

// updSeams are the machine seams of the update commands; the zero value is the real thing.
type updSeams struct {
	Client   *didleupdate.Client                 // nil: the production client
	FS       didleupdate.FS                      // nil: the real filesystem
	SelfTest func(bundle, to string) error       // nil: run the new launcher with --selftest-update
	Restart  func(exe string, args []string) int // nil: start the new launcher as a child and wait
	Helper   func(bundle string) error           // nil: the temp-copy helper (only used where the running exe cannot be renamed)
	GOARCH   string                              // nil-safe: runtime.GOARCH
}

// updater is one invocation of an update command.
type updater struct {
	d    deps
	root string // bundle folder
	data string
	set  Settings
	goos string
	fs   didleupdate.FS
	out  io.Writer
	errw io.Writer
}

func newUpdater(d deps, root, data string, set Settings, goos string) *updater {
	var f didleupdate.FS = didleupdate.OSFS{}
	if d.Upd.FS != nil {
		f = d.Upd.FS
	}
	return &updater{d: d, root: root, data: data, set: set, goos: goos, fs: f, out: d.Stdout, errw: d.Stderr}
}

func (u *updater) say(f string, a ...any)  { fmt.Fprintf(u.out, f+"\n", a...) }
func (u *updater) warn(f string, a ...any) { fmt.Fprintf(u.errw, "didle: "+f+"\n", a...) }

func (u *updater) offline() bool { return strings.EqualFold(u.d.Getenv(envUpdate), "off") }

func (u *updater) arch() string {
	a := firstNonEmpty(u.d.Upd.GOARCH, runtime.GOARCH)
	if a == "amd64" {
		return "x86_64" // the manifest's name for it
	}
	return a
}

func (u *updater) client() *didleupdate.Client {
	if u.d.Upd.Client != nil {
		return u.d.Upd.Client
	}
	c := &didleupdate.Client{Offline: u.offline(), UserAgent: "didle-updater/" + u.installed()}
	// Dev-only drill override (DIDLE_DEV=1 and DIDLE_UPDATE_BASE); a bad value must not fall back to GitHub.
	if _, err := didleupdate.ApplyBase(c, u.d.Getenv); err != nil {
		u.warn("%v", err)
		c.Offline = true
	}
	return c
}

// installed is the first line of the bundle's VERSION file (what the swap compares), else the build's own version.
func (u *updater) installed() string {
	b, err := os.ReadFile(filepath.Join(u.root, "VERSION"))
	if err == nil {
		if v := didleupdate.ParseVersionFile(b); v != "" {
			return v
		}
	}
	return bundleVersion
}

// preflight is the part every outbound command shares. The returned code is non-zero when the command must stop.
func (u *updater) preflight() (didleupdate.Install, int) {
	var in didleupdate.Install
	if keys, err := didleupdate.TrustedKeys(); err != nil || len(keys) == 0 {
		u.warn("%s", notEnabled)
		return in, exitSetup
	}
	if u.offline() {
		u.warn("updates are switched off (%s=off)", envUpdate)
		return in, exitSetup
	}
	v := u.installed()
	if _, err := selfupdate.ParseVersion(v); err != nil {
		u.warn("this is a development build (version %q); only a released bundle can update itself", v)
		return in, exitSetup
	}
	return didleupdate.Install{Version: v, DataSchema: u.set.Schema, Channel: u.set.UpdateChannel}, exitOK
}

// check asks the release feed and admits the result against the floor in data/update/state.json.
func (u *updater) check(ctx context.Context, in didleupdate.Install) (didleupdate.Release, error) {
	st, err := u.loadState()
	if err != nil {
		return didleupdate.Release{}, err
	}
	rel, _, err := u.client().Check(ctx, "", u.set.UpdateChannel)
	if err != nil {
		return rel, err
	}
	if rel.Manifest.InstalledRevoked(in.Version) {
		u.warn("version %s has been revoked by the release feed; update as soon as you can", in.Version)
	}
	return rel, rel.Manifest.Admit(in, st.floor())
}

// cmdUpdate is `didle --update [--check]`.
func (u *updater) cmdUpdate(ctx context.Context, checkOnly bool) int {
	in, code := u.preflight()
	if code != exitOK {
		return code
	}
	rel, err := u.check(ctx, in)
	switch {
	case errors.Is(err, didleupdate.ErrNotNewer):
		u.say("didle %s is up to date", in.Version)
		return exitOK
	case errors.Is(err, didleupdate.ErrNoRelease):
		u.say("no release found; didle %s is the newest you can have", in.Version)
		return exitOK
	case err != nil:
		u.warn("update check failed: %v", err)
		return exitFail
	}
	m := rel.Manifest
	a, err := m.PickAsset(u.goos, u.arch())
	if err != nil {
		u.warn("%v", err)
		return exitFail
	}
	u.say("didle %s is available (you have %s)%s", m.Version, in.Version, channelNote(m.Channel))
	if m.Notes != "" {
		u.say("%s", m.Notes)
	}
	if checkOnly {
		u.say("nothing was downloaded; run didle --update to install it")
		return exitOK
	}
	u.say("download %d MB, unpacked %d MB", a.Size>>20, a.UnpackedSize>>20)
	if err := didleupdate.CheckSpace(u.root, a.Size, a.UnpackedSize); err != nil {
		u.warn("%v", err)
		return exitFail
	}
	path, err := u.client().Download(ctx, rel, u.goos, u.arch(), didleupdate.StagePath(u.root, "dl"), nil)
	if err != nil {
		u.warn("download failed: %v", err)
		return exitFail
	}
	raw, err := m.Marshal()
	if err != nil {
		u.warn("%v", err)
		return exitFail
	}
	sum := sha256.Sum256(raw)
	err = didleupdate.Stage(u.root, m, hex.EncodeToString(sum[:]), path, a, didleupdate.StageOptions{
		Validate: func(dir string) error { _, err := FindLayoutOS(os.DirFS(dir), dir, u.goos); return err },
	})
	if err != nil {
		u.warn("could not stage the update: %v (your install is untouched)", err)
		return exitFail
	}
	u.say("downloaded and verified %s", m.Version)
	return u.offerApply(ctx, m.Version)
}

func channelNote(c string) string {
	if c == didleupdate.ChannelRC {
		return " [release candidate]"
	}
	return ""
}

// offerApply installs now when no other didle runs on this data folder and a person answers yes; else it says
// the update applies at the next start.
func (u *updater) offerApply(ctx context.Context, to string) int {
	later := func() int {
		u.say("%s is ready; it is installed the next time you start didle", to)
		return exitOK
	}
	if u.d.Stdin == nil || !u.d.Interactive {
		return later()
	}
	release, err := AcquireLock(filepath.Join(u.data, "didle.lock"))
	if err != nil { // a running didle holds it: staged only
		return later()
	}
	fmt.Fprintf(u.out, "Install %s now? [y/N] ", to)
	ans, _ := bufio.NewReader(u.d.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(ans)); a != "y" && a != "yes" {
		release()
		return later()
	}
	res, code := u.applyLocked()
	release()
	if res == applyDone {
		u.say("start didle again to use %s", to)
	}
	return code
}

type applyResult int

const (
	applyNone applyResult = iota // nothing staged
	applyDone
	applyFailed // rolled back; the old version keeps running
	applyBroken // an interrupted update could not be recovered: do not start on a half-swapped folder
	applyDelegated
)

func (u *updater) options(rollback bool) didleupdate.Options {
	st := u.d.Upd.SelfTest
	if st == nil {
		st = func(bundle, to string) error {
			return didleupdate.RunSelfTest(bundle, didleupdate.LauncherName(), to, selfTestLimit)
		}
	}
	h := u.d.Upd.Helper
	if h == nil {
		h = func(bundle string) error { return startSwapHelper(bundle, rollback) }
	}
	return didleupdate.Options{SelfTest: st, Helper: h, RenameRetries: 20, RetryWait: 500 * time.Millisecond}
}

// applyLocked recovers an interrupted swap, then applies a READY stage. The caller holds the data lock.
func (u *updater) applyLocked() (applyResult, int) {
	if note, err := didleupdate.Recover(u.fs, u.root); err != nil {
		u.warn("cannot recover the interrupted update: %v", err)
		return applyBroken, exitFail
	} else if note != "" {
		u.say("%s", note)
	}
	if err := didleupdate.WipeIncomplete(u.root); err != nil {
		u.warn("cannot clean the half-staged update: %v", err)
	}
	ready, err := didleupdate.ReadReady(u.root)
	if err != nil {
		return applyNone, exitOK
	}
	res, err := didleupdate.Apply(u.fs, u.root, u.options(false))
	switch {
	case errors.Is(err, didleupdate.ErrDelegated):
		u.say("finishing the update in a helper process; start didle again in a few seconds")
		return applyDelegated, exitOK
	case err != nil:
		u.warn("the update to %s failed and was rolled back: %v; you keep running %s", res.To, err, res.From)
		if errors.Is(err, didleupdate.ErrNoHelper) || strings.Contains(err.Error(), "used by another process") {
			u.warn("close Explorer windows and anything else open in this folder, then run didle --update again")
		}
		return applyFailed, exitFail
	}
	if err := u.recordApplied(res.From, res.To, ready.Seq); err != nil {
		u.warn("updated, but cannot write %s: %v", filepath.Join(u.data, filepath.FromSlash(stateRel)), err)
	}
	u.clearSwapResult()
	u.say("updated %s -> %s", res.From, res.To)
	return applyDone, exitOK
}

// startupApply is the hook at the top of run: recover and apply under the lock. restart is true when the new
// launcher took over (code is its exit status). A busy lock is not an error here: the normal start reports it.
func (u *updater) startupApply(args []string) (done bool, code int) {
	if _, err := os.Stat(didleupdate.StagePath(u.root)); err != nil {
		return false, exitOK
	}
	release, err := AcquireLock(filepath.Join(u.data, "didle.lock"))
	if err != nil {
		return false, exitOK
	}
	res, code := u.applyLocked()
	release()
	switch res {
	case applyDelegated:
		return true, exitOK
	case applyBroken:
		return true, code
	case applyFailed:
		return false, exitOK // rolled back: the old version starts as if nothing happened
	case applyDone:
		restart := u.d.Upd.Restart
		if restart == nil {
			restart = restartAsChild
		}
		return true, restart(filepath.Join(u.root, didleupdate.LauncherName()), args)
	}
	return false, exitOK
}

// restartAsChild runs the new launcher with the original arguments and passes its exit status on.
func restartAsChild(exe string, args []string) int {
	c := exec.Command(exe, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "didle: cannot start the updated launcher: %v\n", err)
		return exitFail
	}
	return exitOK
}

// cmdRollback is `didle --rollback`: the one kept previous generation comes back.
func (u *updater) cmdRollback() int {
	release, err := AcquireLock(filepath.Join(u.data, "didle.lock"))
	if err != nil {
		u.warn("%v", err)
		return exitSetup
	}
	defer release()
	if note, err := didleupdate.Recover(u.fs, u.root); err != nil {
		u.warn("cannot recover the interrupted update: %v", err)
		return exitFail
	} else if note != "" {
		u.say("%s", note)
	}
	res, err := didleupdate.Rollback(u.fs, u.root, u.options(true))
	switch {
	case errors.Is(err, didleupdate.ErrNothing):
		u.say("no previous version is kept; nothing to roll back")
		return exitOK
	case errors.Is(err, didleupdate.ErrDelegated):
		u.say("finishing the rollback in a helper process; start didle again in a few seconds")
		return exitOK
	case err != nil:
		u.warn("rollback failed: %v", err)
		return exitFail
	}
	u.say("rolled back %s -> %s. Your data was not touched; if %s changed its format, didle says so at the next start", res.From, res.To, res.From)
	return exitOK
}

// cmdClean is `didle --clean-update`: delete the staging folder (previous version, backups, a staged update).
func (u *updater) cmdClean() int {
	release, err := AcquireLock(filepath.Join(u.data, "didle.lock"))
	if err != nil {
		u.warn("%v", err)
		return exitSetup
	}
	defer release()
	if _, err := didleupdate.Recover(u.fs, u.root); err != nil {
		u.warn("cannot recover the interrupted update: %v", err)
		return exitFail
	}
	if err := didleupdate.CleanUpdate(u.fs, u.root); err != nil {
		u.warn("%v", err)
		return exitFail
	}
	u.say("update leftovers deleted; the previous version can no longer be rolled back")
	return exitOK
}

// selfTest is `didle --selftest-update <to>`, run by the OLD launcher on the NEW one before the swap commits. It
// never starts the game and touches no file.
func (u *updater) selfTest(to string) int {
	if _, err := FindLayoutOS(os.DirFS(u.root), u.root, u.goos); err != nil {
		u.warn("self-test: %v", err)
		return exitFail
	}
	if v := u.installed(); v != to {
		u.warn("self-test: VERSION is %q, expected %q", v, to)
		return exitFail
	}
	if bundleVersion != "dev" && bundleVersion != to {
		u.warn("self-test: this launcher is version %s, expected %s", bundleVersion, to)
		return exitFail
	}
	u.say("%s", VersionLine())
	return exitOK
}

// startupCheck is the opt-in check (update_check): one request, one message, no download. Failures are a log line.
func (u *updater) startupCheck(ctx context.Context) {
	in, code := u.preflightQuiet()
	if code != exitOK || !didleupdate.AutoCheckTake(u.data, time.Now()) { // at most one automatic check a day
		return
	}
	ctx, cancel := context.WithTimeout(ctx, startupCheckMax)
	defer cancel()
	rel, err := u.check(ctx, in)
	switch {
	case err == nil:
		u.say("Update %s is available: run didle --update", rel.Manifest.Version)
	case errors.Is(err, didleupdate.ErrNotNewer), errors.Is(err, didleupdate.ErrNoRelease), ctx.Err() != nil:
	default:
		fmt.Fprintf(u.errw, "didle: update check failed: %v\n", err)
	}
}

// preflightQuiet is preflight without the messages: a disabled check at startup says nothing.
func (u *updater) preflightQuiet() (didleupdate.Install, int) {
	saved := u.errw
	u.errw = io.Discard
	defer func() { u.errw = saved }()
	return u.preflight()
}

// startSwapHelper is the Windows fallback of design 7.4 (U until the drill): copy this launcher to a temp file and
// let that copy swap the folder after this process has exited.
func startSwapHelper(bundle string, rollback bool) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("didle-swap-%d%s", os.Getpid(), filepath.Ext(self)))
	if err := copyFile(self, tmp); err != nil {
		return err
	}
	args := []string{"--swap-from", bundle}
	if rollback {
		args = append(args, "--rollback")
	}
	return exec.Command(tmp, args...).Start()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// helperMain is `didle --swap-from DIR`, the helper process: wait for the launcher that started it to release the
// lock, apply the staged update (or roll back when asked), say the result.
func helperMain(d deps, bundle, goos string, rollback bool) int {
	data := filepath.Join(bundle, relData)
	u := newUpdater(d, bundle, data, Settings{}, goos)
	var release func()
	var err error
	for i := 0; i < 40; i++ {
		if release, err = AcquireLock(filepath.Join(data, "didle.lock")); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	op := "update"
	if rollback {
		op = "rollback"
	}
	// The helper has no console: its result goes into .upd/last-swap.json, which the next start prints.
	defer helperCleanup(d, u)
	if err != nil {
		u.warn("the update helper could not get the data lock: %v", err)
		_ = u.writeSwapResult(swapResult{Op: op, Step: "lock", Error: "could not get the data lock: " + err.Error(), Kept: keptNote(nil)})
		return exitFail
	}
	defer release()
	opt := u.options(rollback)
	opt.AsHelper = true
	var seq int64
	var res didleupdate.Result
	if rollback {
		res, err = didleupdate.Rollback(u.fs, bundle, opt)
	} else {
		if r, rerr := didleupdate.ReadReady(bundle); rerr == nil {
			seq = r.Seq
		}
		res, err = didleupdate.Apply(u.fs, bundle, opt)
	}
	if err != nil {
		u.warn("update helper: %v", err)
		_ = u.writeSwapResult(swapResult{Op: op, Step: "swap", Error: err.Error(), From: res.From, To: res.To, Kept: keptNote(err)})
		return exitFail
	}
	if err := u.recordApplied(res.From, res.To, seq); err != nil {
		u.warn("cannot write the update state: %v", err)
	}
	u.clearSwapResult()
	u.say("updated %s -> %s; start didle again", res.From, res.To)
	return exitOK
}

// updState is data/update/state.json, written by the launcher (Apply does not): the anti-rollback floor and the
// last applied update.
type updState struct {
	Seq     int64  `json:"seq"`
	Version string `json:"version"`
	Applied *struct {
		From string `json:"from"`
		To   string `json:"to"`
		At   string `json:"at"`
	} `json:"applied,omitempty"`
}

func (s updState) floor() didleupdate.Floor { return didleupdate.Floor{Seq: s.Seq, Version: s.Version} }

func (u *updater) statePath() string { return filepath.Join(u.data, filepath.FromSlash(stateRel)) }

func (u *updater) loadState() (updState, error) {
	var s updState
	b, err := os.ReadFile(u.statePath())
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	// A broken floor must not silently become zero: that would re-open the downgrade door.
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s is damaged (%v); fix or delete it", u.statePath(), err)
	}
	return s, nil
}

// recordApplied raises the floor to the version that was just installed. A rollback does not lower it.
func (u *updater) recordApplied(from, to string, seq int64) error {
	s, err := u.loadState()
	if err != nil {
		return err
	}
	f := s.floor().Advance(didleupdate.Manifest{Version: to, Seq: seq})
	s.Seq, s.Version = f.Seq, f.Version
	s.Applied = &struct {
		From string `json:"from"`
		To   string `json:"to"`
		At   string `json:"at"`
	}{from, to, time.Now().UTC().Format(time.RFC3339)}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(u.statePath()), 0o700); err != nil {
		return err
	}
	tmp := u.statePath() + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, u.statePath())
}

// syncWriter serialises writes from the announce and update-check goroutines.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// helperCleanup runs when the helper ends: it asks the OS to delete the helper's own temp copy after it has
// exited (a running exe cannot delete itself on Windows) and sweeps older copies of earlier runs.
func helperCleanup(d deps, u *updater) {
	if isHelperCopy(d.Exe, d.Tmp) {
		scheduleSelfDelete(d.Exe)
	}
	if d.Tmp != "" {
		cleanSwapHelpers(d.Tmp, u.now(), d.alive())
	}
}
