// Command didle is the launcher of the portable stand-alone d.idle folder (slice 1, Linux; docs/standalone-bundle.md).
// It checks the bundle and the user's game folder, then starts the tap (d2dview) and the bot (d2bot --managed, which
// starts the fork's d2d headless as its child over the control socket) and serves the dashboard on loopback only.
//
//	didle --game DIR --name HERO [--class N] [--goals SPEC]   first start (the choices are remembered in <data>/didle.json)
//	didle                                                       later starts
//	didle --check                                               validate the bundle and the game folder, start nothing
//	didle --dry-run [--json]                                    print the resolved commands (tokens masked), start nothing
//
// Other flags: --data DIR (default <bundle>/data, env DIDLE_DATA), --ignore-version, --open (open the dashboard in
// the default browser), --grace DURATION (how long the bot may take to save on stop, default 45s). Exit codes: 0 ok,
// 64 the setup is wrong (message says what to do), 1 a run failed.
//
// The binary is named didle in the bundle; the package directory is didlebundle so it does not collide with didleboot.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitSetup = 64
)

// deps are the machine seams of run, so the whole start path is testable without a game.
type deps struct {
	Stdout, Stderr io.Writer
	Getenv         func(string) string
	Environ        []string
	Exe            string // path of the launcher: the bundle root is its folder
	Tmp            string
	UID            int
	Listen         func(network, addr string) (net.Listener, error)
	Token          func() string
	Interfaces     func() ([]NetIface, error) // nil: SystemInterfaces
	Rand           io.Reader                  // nil: crypto/rand; the access token source
	NewRunner      func(logDir string) Runner
	Open           func(url string)
	Tick           func() <-chan time.Time // dashboard token poll
	Tables         func() (Tables, error)  // nil: the embedded gamefiles.json; tests pass tiny sizes
	Stdin          io.Reader               // nil in tests: no wizard
	Interactive    bool                    // Stdin is a terminal: the wizard may start by itself on a first run
	Home           string
	GOOS           string
	SaveDirs       []string    // where d2d keeps hero saves outside the data folder (EngineSaveDirs)
	PatchSrc       PatchSource // the pinned patch (zero: DefaultPatchSource)
	Upd            updSeams    // self-update seams (update.go); zero is the real thing
}

func realDeps() deps {
	exe, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return deps{
		Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv, Environ: os.Environ(), Exe: exe, Tmp: os.TempDir(), UID: os.Getuid(),
		Listen: net.Listen,
		Token: func() string {
			b := make([]byte, 24)
			_, _ = rand.Read(b)
			return hex.EncodeToString(b)
		},
		NewRunner: func(dir string) Runner { return ExecRunner{LogDir: dir} },
		Open: func(u string) {
			name, args := browserCmd(runtime.GOOS, u)
			if err := exec.Command(name, args...).Start(); err != nil {
				fmt.Fprintln(os.Stderr, "didle: could not open a browser; open the address above yourself")
			}
		},
		Tick:  func() <-chan time.Time { return time.After(250 * time.Millisecond) },
		Stdin: os.Stdin, Interactive: isTerminal(os.Stdin), GOOS: runtime.GOOS, Home: home(),
		SaveDirs: EngineSaveDirs(runtime.GOOS, os.Getenv, documentsFolder()),
	}
}

func home() string { h, _ := os.UserHomeDir(); return h }

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func main() {
	// Pdeathsig belongs to the thread that starts a child (proc_linux.go): start them from this goroutine, pinned.
	runtime.LockOSThread()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], realDeps()))
}

func run(ctx context.Context, args []string, d deps) int {
	fl := flag.NewFlagSet("didle", flag.ContinueOnError)
	fl.SetOutput(d.Stderr)
	d.Stdout = &syncWriter{w: d.Stdout} // the dashboard announcement and the update check print from goroutines
	var (
		game   = fl.String("game", "", "your classic Diablo II 1.14d folder (read only; remembered)")
		data   = fl.String("data", firstNonEmpty(d.Getenv("DIDLE_DATA")), "data folder (default <bundle>/data)")
		name   = fl.String("name", "", "hero name (remembered)")
		class  = fl.String("class", "", "d2d class INDEX of a NEW hero (Sorceress is 4; the first-run questions show it; remembered; unused once the hero has a save)")
		goals  = fl.String("goals", "", "goal spec (remembered)")
		access = fl.String("access", "", "dashboard access: loopback (default, this computer only), lan or tailscale (remembered; needs the access token)")
		iface  = fl.String("iface", "", "with access lan: the network interface to listen on when there are several (remembered)")
		ignore = fl.Bool("ignore-version", false, "continue although Patch_D2.mpq is not a known 1.14d file")
		check  = fl.Bool("check", false, "validate the bundle and the game folder, start nothing (never asks questions)")
		dry    = fl.Bool("dry-run", false, "print the resolved commands and the variables the launcher adds, start nothing (never asks questions)")
		asJSON = fl.Bool("json", false, "with --dry-run: print the plan as JSON (tokens masked) instead of text")
		ver    = fl.Bool("version", false, "print the bundle version and the bot commit, then exit")
		open   = fl.Bool("open", false, "open the dashboard in the default browser")
		grace  = fl.Duration("grace", DefaultGrace, "how long the bot may take to save the hero on stop")
		setup  = fl.Bool("setup", false, "run the first-run questions again (change the game folder, hero or class)")
		offer  = fl.Bool("offer-patch", false, "in the questions, offer to download the official patch when the game folder is not 1.14d (you still have to type the confirmation)")
		update = fl.Bool("update", false, "check for a newer release, download it, verify it and stage it (nothing else ever downloads); with --check only say whether one exists")
		rollbk = fl.Bool("rollback", false, "go back to the version kept before the last update")
		clean  = fl.Bool("clean-update", false, "delete the kept previous version, data backups and any staged update")
		selftu = fl.String("selftest-update", "", "internal: the old launcher runs this on a freshly swapped-in version")
		swapFr = fl.String("swap-from", "", "internal: the update helper process, given the bundle folder")
		rssMB  = fl.Int("d2d-rss-mb", DefaultRSSLimit>>20, "stop d2d when it stays above this many MB of memory (0 = no limit); the bot then restarts it")
	)
	if err := fl.Parse(args); err != nil {
		return exitSetup
	}
	if *ver {
		fmt.Fprintln(d.Stdout, VersionLine())
		return exitOK
	}
	if *asJSON && !*dry {
		fmt.Fprintln(d.Stderr, "didle: --json goes with --dry-run")
		return exitSetup
	}
	if *swapFr != "" {
		return helperMain(d, *swapFr, firstNonEmpty(d.GOOS, runtime.GOOS), *rollbk)
	}
	if *update && (*rollbk || *clean) || *rollbk && *clean {
		fmt.Fprintln(d.Stderr, "didle: --update, --rollback and --clean-update are separate commands")
		return exitSetup
	}
	if *check && !*update && (*rollbk || *clean) {
		fmt.Fprintln(d.Stderr, "didle: --check goes with --update")
		return exitSetup
	}
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(d.Stderr, "didle: "+format+"\n", a...)
		return code
	}

	root := filepath.Dir(d.Exe)
	goos := firstNonEmpty(d.GOOS, runtime.GOOS)
	l, err := FindLayoutOS(os.DirFS(root), root, goos)
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	if err := CheckBundlePath(os.DirFS(root), root, goos); err != nil {
		return fail(exitSetup, "%v", err)
	}
	patchSrc := d.PatchSrc
	if patchSrc.SHA256 == "" {
		patchSrc = DefaultPatchSource
	}
	if *data != "" {
		if l.Data, err = filepath.Abs(*data); err != nil {
			return fail(exitSetup, "%v", err)
		}
	}
	if err := os.MkdirAll(l.Data, 0o700); err != nil {
		return fail(exitSetup, "cannot use the data folder %s: %v (pass --data with a folder you can write to)", l.Data, err)
	}
	securePath(l.Data, true) // Windows: owner-only ACL (the 0700 above means nothing there); no-op elsewhere

	setFile := filepath.Join(l.Data, "didle.json")
	set, err := LoadSettings(setFile)
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	upd := newUpdater(d, root, l.Data, set, goos)
	switch {
	case *selftu != "":
		return upd.selfTest(*selftu)
	case *update:
		return upd.cmdUpdate(ctx, *check)
	case *rollbk:
		return upd.cmdRollback()
	case *clean:
		return upd.cmdClean()
	}
	if !*check && !*dry {
		if done, code := upd.startupApply(args); done {
			return code
		}
	}
	if *game != "" {
		if set.Game, err = filepath.Abs(*game); err != nil {
			return fail(exitSetup, "%v", err)
		}
	}
	set.Name = firstNonEmpty(*name, set.Name)
	set.Goals = firstNonEmpty(*goals, set.Goals)
	set.Access = firstNonEmpty(*access, set.Access)
	set.Iface = firstNonEmpty(*iface, set.Iface)
	if *class != "" {
		c, err := strconv.Atoi(*class)
		if err != nil || c < 0 {
			return fail(exitSetup, "--class must be a d2d class index (0 or more), got %q", *class)
		}
		set.Class = &c
	}
	load := d.Tables
	if load == nil {
		load = LoadTables
	}
	tables, err := load()
	if err != nil {
		return fail(exitFail, "%v", err)
	}
	// --check and --dry-run never ask: they say what is missing, one sentence per item.
	if *check || *dry {
		if m := set.Missing(!*check); len(m) > 0 {
			for _, s := range m {
				fmt.Fprintf(d.Stderr, "didle: missing: %s\n", s)
			}
			return exitSetup
		}
	}
	// First run (or --setup): ask. Only on a terminal; a script that passes no game folder still gets the sentence.
	if d.Stdin != nil && !*check && !*dry && (*setup || d.Interactive && (set.Game == "" || set.Name == "")) {
		w, err := newWizard(d, l.Data, tables, *offer)
		if err != nil {
			return fail(exitFail, "%v", err)
		}
		if set, err = w.Run(ctx, set); err != nil {
			return fail(exitSetup, "%v", err)
		}
		if err := SaveSettings(setFile, set); err != nil {
			return fail(exitFail, "cannot save the settings: %v", err)
		}
	}
	if *check {
		set, err = set.ValidateFolder()
	} else {
		set, err = set.Validate()
	}
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	rep := CheckGame(os.DirFS(set.Game), tables)
	info := d.Stdout
	if *asJSON {
		info = d.Stderr // stdout carries the JSON only
	}
	fmt.Fprintf(info, "game folder: %s (%s)\n", rep.Verdict, rep.Summary)
	// A verified patch installer in the data folder replaces the folder's own Patch_D2.mpq as the version (patchuse.go).
	patched := rep.Verdict == VerdictWrongVersion && PatchVerified(l.Data, patchSrc)
	if patched {
		fmt.Fprintf(info, "the pinned 1.14d patch installer in %s is used as the patch layer\n", PatchDir(l.Data))
	}
	if !rep.Launchable(*ignore || patched) {
		return fail(exitSetup, "%s", rep.Fix)
	}
	if rep.Verdict != VerdictOK && !patched {
		fmt.Fprintf(info, "warning: %s Patch_D2.mpq fingerprint %s\n", rep.Fix, rep.SHA256)
	}
	gameDir := filepath.Join(set.Game, rep.Sub)
	if firstNonEmpty(d.GOOS, runtime.GOOS) == "linux" {
		if lr := CheckLibs(l.Daemon, filepath.Join(filepath.Dir(l.Daemon), "lib"), d.Getenv("LD_LIBRARY_PATH"), systemDirs()); !lr.OK() {
			return fail(exitSetup, "%s", lr.Message())
		}
	}
	if *check {
		return exitOK
	}

	bind, watchTok, err := d.exposure(set, filepath.Join(l.Data, "watch.token"))
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	saved := HasSave(os.DirFS(l.Data), set.Name)
	if !saved && (HasLegacySave(os.DirFS(l.Data), set.Name) || HasEngineSave(d.SaveDirs, set.Name)) {
		// winfix2 rule: never create a level-1 hero over an existing save.
		return fail(exitSetup, "hero %s has a saved game outside the bundle (%s), but this launcher keeps heroes in %s. "+
			"Copy %s.d2s (and its .key/.ma0 files) from that folder into %s, or pick another --name; nothing was started or created.",
			set.Name, legacyWhere(d.SaveDirs, l.Data), filepath.Join(l.Data, "save"), set.Name, filepath.Join(l.Data, "save"))
	}
	runDir := RunDir(d.Getenv, d.Tmp, d.UID, l.Data)
	ports, err := PickPorts(d.Listen)
	if err != nil {
		return fail(exitFail, "%v", err)
	}
	patch := PatchPath(l.Data)
	if fi, err := os.Stat(patch); err != nil || !fi.Mode().IsRegular() {
		patch = ""
	}
	plan, err := BuildPlan(PlanInput{L: l, Patch: patch, Game: gameDir, Set: set, Saved: saved, Ports: ports, RunDir: runDir,
		Token: d.Token(), BaseEnv: d.Environ, Realtime: true, Bind: bind, WatchToken: watchTok})
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	withLibPath(&plan, filepath.Join(filepath.Dir(l.Daemon), "lib"), firstNonEmpty(d.GOOS, runtime.GOOS))
	if *dry {
		if *asJSON {
			if err := plan.WriteJSON(d.Stdout); err != nil {
				return fail(exitFail, "%v", err)
			}
			return exitOK
		}
		fmt.Fprint(d.Stdout, plan.Masked())
		return exitOK
	}

	if err := os.MkdirAll(filepath.Join(runDir, "shots"), 0o700); err != nil {
		return fail(exitFail, "cannot create %s: %v", runDir, err)
	}
	release, err := AcquireLock(filepath.Join(l.Data, "didle.lock"))
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	defer release()
	if err := recordDataVersion(l.Data); err != nil {
		fmt.Fprintf(d.Stderr, "didle: cannot record the bundle version in %s: %v\n", l.Data, err)
	}
	if err := SaveSettings(setFile, set); err != nil {
		return fail(exitFail, "cannot save the settings: %v", err)
	}

	if set.UpdateCheck {
		var wg sync.WaitGroup
		cctx, stopCheck := context.WithCancel(ctx)
		wg.Add(1)
		go func() { defer wg.Done(); newUpdater(d, root, l.Data, set, goos).startupCheck(cctx) }()
		defer func() { stopCheck(); wg.Wait() }()
	}
	// The dashboard address is known now; the token appears once d2bot has created it.
	// run waits for announce before returning, so nothing writes to d.Stdout after run is done.
	actx, stopAnnounce := context.WithCancel(ctx)
	announced := make(chan struct{})
	go func() { defer close(announced); announce(actx, d, plan, set, *open) }()
	defer func() { stopAnnounce(); <-announced }()
	stateFile := filepath.Join(l.Data, "state.json")
	_ = writeState(stateFile, plan, ports)
	defer os.Remove(stateFile)

	logf := func(f string, a ...any) { fmt.Fprintf(d.Stderr, "didle: "+f+"\n", a...) }
	if err := Run(ctx, d.NewRunner(filepath.Join(l.Data, "logs")), plan, RunOpts{Grace: *grace, Logf: logf, Watch: ProcWatch(uint64(max(*rssMB, 0))<<20, logf)}); err != nil {
		return fail(exitFail, "%v (logs in %s)", err, filepath.Join(l.Data, "logs"))
	}
	return exitOK
}

// exposure resolves the listen address and the access token for the access setting. Loopback needs neither (d2bot
// makes its own token). lan or tailscale returns the interface address and a stored token of MinTokenLen or more,
// created when missing; any failure refuses the start.
func (d deps) exposure(set Settings, tokenFile string) (bind, token string, err error) {
	if !Exposed(set.Access) {
		return "127.0.0.1", "", nil
	}
	ifs := d.Interfaces
	if ifs == nil {
		ifs = SystemInterfaces
	}
	list, err := ifs()
	if err != nil {
		return "", "", fmt.Errorf("cannot list the network interfaces: %v", err)
	}
	if bind, err = ResolveBind(set, list); err != nil {
		return "", "", err
	}
	r := d.Rand
	if r == nil {
		r = RandomSource
	}
	if token, err = EnsureToken(tokenFile, r); err != nil {
		return "", "", err
	}
	return bind, token, nil
}

// announce prints the dashboard address and, once d2bot has written the token file, the URL that logs the owner in.
func announce(ctx context.Context, d deps, p Plan, set Settings, open bool) {
	if Exposed(set.Access) {
		fmt.Fprintf(d.Stdout, "dashboard (%s): %s\nthis is plain http: anyone on that network who gets the link below can open the dashboard; prefer tailscale\n", set.Access, p.Dashboard)
	} else {
		fmt.Fprintf(d.Stdout, "dashboard (this computer only): %s\n", p.Dashboard)
	}
	tok, ok := waitToken(ctx, func() string { b, _ := os.ReadFile(p.TokenFile); return string(b) }, d.Tick)
	if !ok {
		return
	}
	securePath(p.TokenFile, false) // d2bot wrote it with mode 0600, which Windows ignores
	u := DashboardURL(p.Dashboard, tok)
	fmt.Fprintf(d.Stdout, "open: %s\n(the link holds your access token: do not share it)\n", u)
	if open && d.Open != nil {
		d.Open(u)
	}
}

// waitToken polls read until it returns a non-blank token or ctx ends. tick yields one wake-up per call.
func waitToken(ctx context.Context, read func() string, tick func() <-chan time.Time) (string, bool) {
	for {
		if t := strings.TrimSpace(read()); t != "" {
			return t, true
		}
		select {
		case <-ctx.Done():
			return "", false
		case <-tick():
		}
	}
}

// state is what a viewer or tray of a later slice reads to find the running launcher.
type state struct {
	PID       int    `json:"pid"`
	Dashboard string `json:"dashboard"`
	Ports     Ports  `json:"ports"`
	Started   string `json:"started"`
}

func writeState(file string, p Plan, ports Ports) error {
	b, err := json.Marshal(state{PID: os.Getpid(), Dashboard: p.Dashboard, Ports: ports, Started: time.Now().UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// withLibPath lets d2d find the libraries the bundle ships in d2d/lib (U: the fork's binary has no rpath for them
// that has been checked; LD_LIBRARY_PATH works either way). The system's own path stays behind it.
// On Windows the variable is PATH (matched without case) and the separator is ";"; the DLLs sit next to d2d.exe there
// (didlepack --os windows), which the loader searches first, so this is the second route.
func withLibPath(p *Plan, lib, goos string) {
	if fi, err := os.Stat(lib); err != nil || !fi.IsDir() {
		return
	}
	name, sep := libPathVar(goos), ":"
	if goos == "windows" {
		sep = ";"
	}
	env := append([]string(nil), p.Bot.Env...)
	val := lib
	for i, e := range env {
		if k, rest, ok := strings.Cut(e, "="); ok && envKeyEqual(goos, k, name) {
			if rest != "" {
				val += sep + rest
			}
			env = append(env[:i], env[i+1:]...)
			break
		}
	}
	env = append(env, name+"="+val)
	p.Bot.Env = env
}

// legacyWhere names the folders that may hold the old save, for the refusal message.
func legacyWhere(dirs []string, data string) string {
	out := append([]string(nil), dirs...)
	out = append(out, filepath.Join(data, "config", "d2d", "save"))
	return strings.Join(out, " or ")
}
