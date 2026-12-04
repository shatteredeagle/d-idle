package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// didle autostart on|off|status: opt-in, per user, no admin and no service (user decision 2026-12-02). Windows keeps
// one value in HKCU\Software\Microsoft\Windows\CurrentVersion\Run, Linux one XDG autostart file, macOS one LaunchAgent plist (autostart_launchagent.go). The entry runs
// `didle --background`: no console window, no browser.

const (
	runValueName = "didle"
	runMaxChars  = 260 // the Run value's documented limit (S Microsoft Run and RunOnce keys)
)

// runKey is the part of the registry autostart uses. The real one is reg.exe (regexe.go); tests pass a fake.
type runKey interface {
	Get() (value string, found bool, err error)
	Set(value string) error
	Delete() error
	// UserDisabled reports whether Task Manager's Startup tab switched the entry off (StartupApproved\Run). It is
	// only read: a good app never re-enables what the user disabled.
	UserDisabled() (bool, error)
}

type autostartEnv struct {
	GOOS   string
	Home   string
	Getenv func(string) string
	Exe    string
	Data   string // set only when it is not the bundle's own data folder
	Reg    runKey
}

// autostartCommand is the command the entry runs.
func (e autostartEnv) autostartCommand() []string {
	c := []string{e.Exe, "--background"}
	if e.Data != "" {
		c = append(c, "--data", e.Data)
	}
	return c
}

func (e autostartEnv) desktopFile() string {
	base := e.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(e.Home, ".config")
	}
	return filepath.Join(base, "autostart", "didle.desktop")
}

// desktopQuote quotes one Exec argument as the Desktop Entry spec asks (S freedesktop.org Desktop Entry
// Specification, "The Exec key"): in double quotes, with " ` $ \ escaped, and % doubled.
func desktopQuote(a string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range a {
		switch r {
		case '"', '`', '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\\': // the value is a string first (\\ is one backslash), then the quoting escapes it again
			b.WriteString(`\\\\`)
		case '%':
			b.WriteString("%%")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func (e autostartEnv) desktopText() string {
	var q []string
	for _, a := range e.autostartCommand() {
		q = append(q, desktopQuote(a))
	}
	return "[Desktop Entry]\nType=Application\nName=d.idle\nComment=Starts the d.idle bot in the background\n" +
		"Exec=" + strings.Join(q, " ") + "\nTryExec=" + e.Exe + "\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
}

// winRunValue is the command line of the Run value; every argument with a space or quote is quoted the Windows way.
func (e autostartEnv) winRunValue() (string, error) {
	var q []string
	for _, a := range e.autostartCommand() {
		if a == "" || strings.ContainsAny(a, " \t\"") {
			a = `"` + strings.ReplaceAll(a, `"`, `\"`) + `"`
		}
		q = append(q, a)
	}
	v := strings.Join(q, " ")
	if len([]rune(v)) > runMaxChars {
		return "", fmt.Errorf("the command line (%d characters) is longer than the %d Windows allows in the Run key; move the d.idle folder to a shorter path first", len([]rune(v)), runMaxChars)
	}
	return v, nil
}

// AutostartState is what `didle autostart status` reports.
type AutostartState struct {
	On       bool   // an entry exists
	Disabled bool   // ... but the user switched it off (Task Manager); it will not run
	Command  string // what the entry runs
	Stale    bool   // the entry points at another didle than this one
}

func (e autostartEnv) status() (AutostartState, error) {
	switch e.GOOS {
	case "linux":
		b, err := os.ReadFile(e.desktopFile())
		if errors.Is(err, fs.ErrNotExist) {
			return AutostartState{}, nil
		}
		if err != nil {
			return AutostartState{}, err
		}
		st := AutostartState{On: true}
		for _, ln := range strings.Split(string(b), "\n") {
			switch {
			case strings.HasPrefix(ln, "Exec="):
				st.Command = strings.TrimPrefix(ln, "Exec=")
			case strings.TrimSpace(ln) == "Hidden=true":
				st.Disabled = true
			}
		}
		st.Stale = !strings.Contains(st.Command, desktopQuote(e.Exe))
		return st, nil
	case "darwin":
		b, err := os.ReadFile(e.launchAgentFile())
		if errors.Is(err, fs.ErrNotExist) {
			return AutostartState{}, nil
		}
		if err != nil {
			return AutostartState{}, err
		}
		args := launchAgentArgs(string(b))
		st := AutostartState{On: true, Command: strings.Join(args, " ")}
		st.Stale = len(args) == 0 || args[0] != e.Exe
		return st, nil
	case "windows":
		v, found, err := e.Reg.Get()
		if err != nil || !found {
			return AutostartState{}, err
		}
		st := AutostartState{On: true, Command: v}
		if st.Disabled, err = e.Reg.UserDisabled(); err != nil {
			return st, err
		}
		want, _ := e.winRunValue()
		st.Stale = v != want
		return st, nil
	}
	return AutostartState{}, errAutostartOS(e.GOOS)
}

func errAutostartOS(goos string) error {
	return fmt.Errorf("autostart is not available on %s yet (Windows, Linux and macOS only)", goos)
}

func (e autostartEnv) set(on bool) error {
	switch e.GOOS {
	case "linux":
		f := e.desktopFile()
		if !on {
			if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return err
		}
		tmp := f + ".tmp"
		if err := os.WriteFile(tmp, []byte(e.desktopText()), 0o644); err != nil {
			return err
		}
		return os.Rename(tmp, f)
	case "darwin":
		f := e.launchAgentFile()
		if !on {
			if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return err
		}
		tmp := f + ".tmp"
		if err := os.WriteFile(tmp, []byte(e.launchAgentText()), 0o644); err != nil {
			return err
		}
		return os.Rename(tmp, f)
	case "windows":
		if !on {
			return e.Reg.Delete()
		}
		v, err := e.winRunValue()
		if err != nil {
			return err
		}
		return e.Reg.Set(v)
	}
	return errAutostartOS(e.GOOS)
}

// cmdAutostart is `didle autostart on|off|status`.
func cmdAutostart(d deps, e autostartEnv, args []string) int {
	if len(args) != 1 || args[0] != "on" && args[0] != "off" && args[0] != "status" {
		fmt.Fprintln(d.Stderr, "didle: usage: didle autostart on|off|status")
		return exitSetup
	}
	if args[0] != "status" {
		if err := e.set(args[0] == "on"); err != nil {
			fmt.Fprintf(d.Stderr, "didle: autostart %s: %v\n", args[0], err)
			if strings.Contains(err.Error(), "not available") {
				return exitSetup
			}
			return exitFail
		}
	}
	st, err := e.status()
	if err != nil {
		fmt.Fprintf(d.Stderr, "didle: autostart: %v\n", err)
		return exitFail
	}
	switch {
	case !st.On:
		fmt.Fprintln(d.Stdout, "didle: autostart is off")
	case st.Disabled:
		fmt.Fprintf(d.Stdout, "didle: autostart is set up but switched off by you (Task Manager, Startup apps); it will not run. Command: %s\n", st.Command)
	case st.Stale:
		fmt.Fprintf(d.Stdout, "didle: autostart is on, but it starts another copy of didle (%s); run didle autostart on here to point it at this one\n", st.Command)
	default:
		fmt.Fprintf(d.Stdout, "didle: autostart is on (starts in the background at login): %s\n", st.Command)
	}
	return exitOK
}
