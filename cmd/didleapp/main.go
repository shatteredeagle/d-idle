// Command didleapp is the launcher inside d.idle.app (Contents/MacOS/d.idle). It keeps a working copy of the bundle in
// ~/Library/Application Support/d.idle/bundle, then hands over to that copy's didle. Design:
// docs/research/mac-installer-2026-12-04.md.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const exitSetup = 64 // didle: "--background needs a game folder and a hero name"

func main() { os.Exit(realMain(os.Args[1:])) }

func supportDir() (string, error) {
	if d := os.Getenv("DIDLE_APP_SUPPORT"); d != "" { // tests and the drill on a scratch folder
		return filepath.Abs(d)
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "Library", "Application Support", "d.idle"), nil
}

func realMain(args []string) int {
	exe, err := os.Executable()
	if err != nil {
		return die("%v", err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return die("%v", err)
	}
	sup, err := supportDir()
	if err != nil {
		return die("%v", err)
	}
	in := &Installer{
		Src:     filepath.Join(filepath.Dir(exe), "..", "Resources", "bundle"),
		Work:    filepath.Join(sup, "bundle"),
		Running: running,
		Logf:    func(f string, a ...any) { fmt.Fprintf(os.Stderr, "d.idle: "+f+"\n", a...) },
	}
	in.Src = filepath.Clean(in.Src)
	if _, err := in.Ensure(); err != nil {
		return die("%v", err)
	}
	didle := filepath.Join(in.Work, "didle")
	helper := menubarHelper(filepath.Dir(exe))
	if helper != "" {
		if err := recordMenubar(sup, helper); err != nil {
			fmt.Fprintf(os.Stderr, "d.idle: menu bar helper path: %v\n", err)
		}
	}

	// Launch Services adds -psn_... on old systems; it is not ours.
	var rest []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-psn_") {
			rest = append(rest, a)
		}
	}
	if len(rest) > 0 { // command line use: d.idle status, d.idle --background --game ..., d.idle autostart on
		return execReplace(didle, rest)
	}
	if helper != "" && os.Getenv("DIDLE_NO_TRAY") == "" {
		startMenubar(helper, didle) // before appStart: the icon is there while the first-run page waits
	}
	return appStart(didle)
}

func die(f string, a ...any) int {
	fmt.Fprintf(os.Stderr, "d.idle: "+f+"\n", a...)
	return 1
}

func execReplace(didle string, args []string) int {
	err := syscall.Exec(didle, append([]string{didle}, args...), os.Environ())
	return die("cannot start %s: %v", didle, err)
}

// running asks the working copy's didle whether an instance is up (status --json prints JSON even when it exits non-zero).
func running(work string) bool {
	st, ok := status(filepath.Join(work, "didle"))
	return ok && st.Running
}

type statusJSON struct {
	Running   bool   `json:"running"`
	Dashboard string `json:"dashboard"`
}

func status(didle string) (statusJSON, bool) {
	out, _ := exec.Command(didle, "status", "--json").Output()
	var s statusJSON
	if json.Unmarshal(out, &s) != nil {
		return s, false
	}
	return s, true
}

// appStart is a double-click: open the dashboard of the running instance, else start one hidden and open the
// browser, else (no game folder or hero yet) run the first-run questions in the browser. Then exit; the bot runs on.
func appStart(didle string) int {
	if st, ok := status(didle); ok && st.Running {
		return run(didle, "open")
	}
	var errOut bytes.Buffer
	c := exec.Command(didle, "--background", "--open")
	c.Stdout, c.Stderr = os.Stdout, &errOut
	err := c.Run()
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == exitSetup {
		return setup(didle) // "needs a game folder and a hero name": the first-run page is the answer, not an error
	}
	os.Stderr.Write(errOut.Bytes())
	if err != nil {
		return die("%v", err)
	}
	return 0
}

func run(didle string, args ...string) int {
	c := exec.Command(didle, args...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return die("%v", err)
	}
	return 0
}

// setup starts `didle --setup --open` detached (own session, output to a log): the browser page asks for the game
// folder and hero, then that process carries on as the running bot. The stub does not wait for it.
func setup(didle string) int {
	sup := filepath.Dir(filepath.Dir(didle))
	logf, err := os.OpenFile(filepath.Join(sup, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return die("%v", err)
	}
	c := exec.Command(didle, "--setup", "--open")
	c.Stdout, c.Stderr = logf, logf
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return die("%v", err)
	}
	return 0
}
