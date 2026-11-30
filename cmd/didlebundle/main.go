// Command didle is the launcher of the portable stand-alone d.idle folder (slice 1, Linux; docs/standalone-bundle.md).
// It checks the bundle and the user's game folder, then starts the tap (d2dview) and the bot (d2bot --managed, which
// starts the fork's d2d headless as its child over the control socket) and serves the dashboard on loopback only.
//
//	didle --game DIR --name HERO [--class N] [--goals SPEC]   first start (the choices are remembered in <data>/didle.json)
//	didle                                                       later starts
//	didle --check                                               validate the bundle and the game folder, start nothing
//	didle --dry-run                                             print the resolved commands (tokens masked), start nothing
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
	NewRunner      func(logDir string) Runner
	Open           func(url string)
	Tick           func() <-chan time.Time // dashboard token poll
	Tables         func() (Tables, error)  // nil: the embedded gamefiles.json; tests pass tiny sizes
	Stdin          io.Reader               // nil in tests: no wizard
	Interactive    bool                    // Stdin is a terminal: the wizard may start by itself on a first run
	Home           string
	GOOS           string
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
			if err := exec.Command("xdg-open", u).Start(); err != nil {
				fmt.Fprintln(os.Stderr, "didle: could not open a browser; open the address above yourself")
			}
		},
		Tick:  func() <-chan time.Time { return time.After(250 * time.Millisecond) },
		Stdin: os.Stdin, Interactive: isTerminal(os.Stdin), GOOS: runtime.GOOS, Home: home(),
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
	var (
		game   = fl.String("game", "", "your classic Diablo II 1.14d folder (read only; remembered)")
		data   = fl.String("data", firstNonEmpty(d.Getenv("DIDLE_DATA")), "data folder (default <bundle>/data)")
		name   = fl.String("name", "", "hero name (remembered)")
		class  = fl.String("class", "", "d2d class index of a NEW hero (remembered; unused once the hero has a save)")
		goals  = fl.String("goals", "", "goal spec (remembered)")
		access = fl.String("access", "", "dashboard access: loopback (default)")
		ignore = fl.Bool("ignore-version", false, "continue although Patch_D2.mpq is not a known 1.14d file")
		check  = fl.Bool("check", false, "validate the bundle and the game folder, start nothing")
		dry    = fl.Bool("dry-run", false, "print the resolved commands, start nothing")
		open   = fl.Bool("open", false, "open the dashboard in the default browser")
		grace  = fl.Duration("grace", DefaultGrace, "how long the bot may take to save the hero on stop")
		setup  = fl.Bool("setup", false, "run the first-run questions again (change the game folder, hero or class)")
		offer  = fl.Bool("offer-patch", false, "in the questions, offer to download the official patch when the game folder is not 1.14d (you still have to type the confirmation)")
		rssMB  = fl.Int("d2d-rss-mb", DefaultRSSLimit>>20, "stop d2d when it stays above this many MB of memory (0 = no limit); the bot then restarts it")
	)
	if err := fl.Parse(args); err != nil {
		return exitSetup
	}
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(d.Stderr, "didle: "+format+"\n", a...)
		return code
	}

	root := filepath.Dir(d.Exe)
	l, err := FindLayout(os.DirFS(root), root)
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	if *data != "" {
		if l.Data, err = filepath.Abs(*data); err != nil {
			return fail(exitSetup, "%v", err)
		}
	}
	if err := os.MkdirAll(l.Data, 0o700); err != nil {
		return fail(exitSetup, "cannot use the data folder %s: %v (pass --data with a folder you can write to)", l.Data, err)
	}

	setFile := filepath.Join(l.Data, "didle.json")
	set, err := LoadSettings(setFile)
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	if *game != "" {
		if set.Game, err = filepath.Abs(*game); err != nil {
			return fail(exitSetup, "%v", err)
		}
	}
	set.Name = firstNonEmpty(*name, set.Name)
	set.Goals = firstNonEmpty(*goals, set.Goals)
	set.Access = firstNonEmpty(*access, set.Access)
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
	// First run (or --setup): ask. Only on a terminal; a script that passes no game folder still gets the sentence.
	if d.Stdin != nil && (*setup || d.Interactive && (set.Game == "" || set.Name == "")) {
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
	if set, err = set.Validate(); err != nil {
		return fail(exitSetup, "%v", err)
	}
	rep := CheckGame(os.DirFS(set.Game), tables)
	fmt.Fprintf(d.Stdout, "game folder: %s (%s)\n", rep.Verdict, rep.Summary)
	if !rep.Launchable(*ignore) {
		return fail(exitSetup, "%s", rep.Fix)
	}
	if rep.Verdict != VerdictOK {
		fmt.Fprintf(d.Stdout, "warning: %s Patch_D2.mpq fingerprint %s\n", rep.Fix, rep.SHA256)
	}
	gameDir := filepath.Join(set.Game, rep.Sub)
	if *check {
		return exitOK
	}

	saved := HasSave(os.DirFS(l.Data), set.Name)
	runDir := RunDir(d.Getenv, d.Tmp, d.UID, l.Data)
	ports, err := PickPorts(d.Listen)
	if err != nil {
		return fail(exitFail, "%v", err)
	}
	plan, err := BuildPlan(PlanInput{L: l, Game: gameDir, Set: set, Saved: saved, Ports: ports, RunDir: runDir,
		Token: d.Token(), BaseEnv: d.Environ, Realtime: true})
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	withLibPath(&plan, filepath.Join(filepath.Dir(l.Daemon), "lib"))
	if *dry {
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
	if err := SaveSettings(setFile, set); err != nil {
		return fail(exitFail, "cannot save the settings: %v", err)
	}

	// The dashboard address is known now; the token appears once d2bot has created it.
	go announce(ctx, d, plan, *open)
	stateFile := filepath.Join(l.Data, "state.json")
	_ = writeState(stateFile, plan, ports)
	defer os.Remove(stateFile)

	logf := func(f string, a ...any) { fmt.Fprintf(d.Stderr, "didle: "+f+"\n", a...) }
	if err := Run(ctx, d.NewRunner(filepath.Join(l.Data, "logs")), plan, RunOpts{Grace: *grace, Logf: logf, Watch: ProcWatch(uint64(max(*rssMB, 0))<<20, logf)}); err != nil {
		return fail(exitFail, "%v (logs in %s)", err, filepath.Join(l.Data, "logs"))
	}
	return exitOK
}

// announce prints the dashboard address and, once d2bot has written the token file, the URL that logs the owner in.
func announce(ctx context.Context, d deps, p Plan, open bool) {
	fmt.Fprintf(d.Stdout, "dashboard (this computer only): %s\n", p.Dashboard)
	tok, ok := waitToken(ctx, func() string { b, _ := os.ReadFile(p.TokenFile); return string(b) }, d.Tick)
	if !ok {
		return
	}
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
func withLibPath(p *Plan, lib string) {
	if fi, err := os.Stat(lib); err != nil || !fi.IsDir() {
		return
	}
	env := append([]string(nil), p.Bot.Env...)
	val := lib
	for i, e := range env {
		if strings.HasPrefix(e, "LD_LIBRARY_PATH=") {
			if rest := strings.TrimPrefix(e, "LD_LIBRARY_PATH="); rest != "" {
				val += string(os.PathListSeparator) + rest
			}
			env = append(env[:i], env[i+1:]...)
			break
		}
	}
	env = append(env, "LD_LIBRARY_PATH="+val)
	p.Bot.Env = env
}
