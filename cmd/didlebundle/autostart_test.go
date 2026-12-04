package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeReg struct {
	val      string
	has      bool
	disabled bool
	err      error
}

func (f *fakeReg) Get() (string, bool, error)  { return f.val, f.has, f.err }
func (f *fakeReg) Set(v string) error          { f.val, f.has = v, true; return f.err }
func (f *fakeReg) Delete() error               { f.val, f.has = "", false; return f.err }
func (f *fakeReg) UserDisabled() (bool, error) { return f.disabled, nil }

func autoDeps() (deps, *bytes.Buffer, *bytes.Buffer) {
	var o, e bytes.Buffer
	return deps{Stdout: &o, Stderr: &e}, &o, &e
}

func TestAutostartLinuxDesktopFile(t *testing.T) {
	home := t.TempDir()
	e := autostartEnv{GOOS: "linux", Home: home, Getenv: func(string) string { return "" }, Exe: "/opt/d 2/didle"}
	d, out, _ := autoDeps()
	if rc := cmdAutostart(d, e, []string{"status"}); rc != exitOK || !strings.Contains(out.String(), "autostart is off") {
		t.Fatalf("off: %d %s", rc, out)
	}
	out.Reset()
	if rc := cmdAutostart(d, e, []string{"on"}); rc != exitOK || !strings.Contains(out.String(), "autostart is on") {
		t.Fatalf("on: %d %s", rc, out)
	}
	b, err := os.ReadFile(filepath.Join(home, ".config", "autostart", "didle.desktop"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"[Desktop Entry]", `Exec="/opt/d 2/didle" "--background"`, "TryExec=/opt/d 2/didle", "Terminal=false"} {
		if !strings.Contains(string(b), w) {
			t.Errorf("desktop file lacks %q:\n%s", w, b)
		}
	}
	if strings.Contains(string(b), "--open") {
		t.Error("a login start must not open a browser")
	}
	// the user hides it (the XDG way): status says so; off removes the file and is idempotent
	if err := os.WriteFile(filepath.Join(home, ".config", "autostart", "didle.desktop"), append(b, "Hidden=true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	cmdAutostart(d, e, []string{"status"})
	if !strings.Contains(out.String(), "switched off by you") {
		t.Errorf("hidden: %s", out)
	}
	for i := 0; i < 2; i++ {
		if rc := cmdAutostart(d, e, []string{"off"}); rc != exitOK {
			t.Fatalf("off %d", rc)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "autostart", "didle.desktop")); err == nil {
		t.Error("off left the file")
	}
	// another bundle's entry is flagged, a custom data folder is kept, XDG_CONFIG_HOME wins
	cfg := t.TempDir()
	e2 := e
	e2.Getenv = func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return cfg
		}
		return ""
	}
	e2.Data = "/data/x"
	if err := e2.set(true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(cfg, "autostart", "didle.desktop")); !strings.Contains(string(b), `"--data" "/data/x"`) {
		t.Errorf("data folder lost: %s", b)
	}
	e2.Exe = "/elsewhere/didle"
	if st, _ := e2.status(); !st.Stale {
		t.Error("an entry for another copy is not flagged")
	}
}

func TestDesktopQuote(t *testing.T) {
	if got := desktopQuote(`a "b" $c %d`); got != `"a \"b\" \$c %%d"` {
		t.Errorf("%s", got)
	}
}

func TestAutostartWindowsFakeRegistry(t *testing.T) {
	reg := &fakeReg{}
	e := autostartEnv{GOOS: "windows", Exe: `C:\Users\me\Games\d idle\didle.exe`, Reg: reg}
	d, out, errb := autoDeps()
	if rc := cmdAutostart(d, e, []string{"on"}); rc != exitOK {
		t.Fatalf("%d %s", rc, errb)
	}
	if want := `"C:\Users\me\Games\d idle\didle.exe" --background`; reg.val != want {
		t.Errorf("run value %q", reg.val)
	}
	reg.disabled = true
	out.Reset()
	cmdAutostart(d, e, []string{"status"})
	if !strings.Contains(out.String(), "switched off by you") {
		t.Errorf("a user-disabled entry must be reported honestly: %s", out)
	}
	if !reg.has {
		t.Error("status changed the registry")
	}
	reg.disabled = false
	e.Exe = `D:\other\didle.exe`
	out.Reset()
	cmdAutostart(d, e, []string{"status"})
	if !strings.Contains(out.String(), "another copy") {
		t.Errorf("stale: %s", out)
	}
	if rc := cmdAutostart(d, e, []string{"off"}); rc != exitOK || reg.has {
		t.Errorf("off left the value")
	}
	// a path that does not fit the 260 characters is refused, nothing is written
	e.Exe = `C:\` + strings.Repeat("long", 70) + `\didle.exe`
	if rc := cmdAutostart(d, e, []string{"on"}); rc != exitFail || reg.has || !strings.Contains(errb.String(), "260") {
		t.Errorf("long path: rc %d %s", rc, errb)
	}
	reg.err = errors.New("access denied")
	if rc := cmdAutostart(d, autostartEnv{GOOS: "windows", Exe: "x", Reg: reg}, []string{"on"}); rc != exitFail {
		t.Errorf("registry error rc %d", rc)
	}
}

func TestAutostartOtherSystemsAndUsage(t *testing.T) {
	d, _, errb := autoDeps()
	if rc := cmdAutostart(d, autostartEnv{GOOS: "freebsd"}, []string{"on"}); rc != exitSetup || !strings.Contains(errb.String(), "not available") {
		t.Errorf("freebsd: %d %s", rc, errb)
	}
	if rc := cmdAutostart(d, autostartEnv{GOOS: "linux"}, []string{"maybe"}); rc != exitSetup {
		t.Errorf("usage rc %d", rc)
	}
}

// reg.exe: the argument lists and the parsing of its output (the real call is for the Windows drill).
func TestRegExeArgsAndParsing(t *testing.T) {
	var calls [][]string
	reply := map[string]string{}
	codes := map[string]int{}
	r := regExe{Run: func(a ...string) (string, int, error) {
		calls = append(calls, a)
		k := a[0] + " " + a[1]
		return reply[k], codes[k], nil
	}}
	reply["query "+runKeyPath] = "\r\nHKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Run\r\n    didle    REG_SZ    \"C:\\a b\\didle.exe\" --background\r\n\r\n"
	v, ok, err := r.Get()
	if err != nil || !ok || v != `"C:\a b\didle.exe" --background` {
		t.Errorf("get %q %v %v", v, ok, err)
	}
	codes["query "+runKeyPath] = 1
	if _, ok, err := r.Get(); ok || err != nil {
		t.Errorf("absent value: %v %v", ok, err)
	}
	if err := r.Set(`"C:\x\didle.exe" --background`); err != nil {
		t.Fatal(err)
	}
	last := calls[len(calls)-1]
	if strings.Join(last, " ") != `add `+runKeyPath+` /v didle /t REG_SZ /d "C:\x\didle.exe" --background /f` {
		t.Errorf("add args %q", last)
	}
	codes["delete "+runKeyPath] = 1
	reply["delete "+runKeyPath] = "ERROR: The system was unable to find the specified registry key or value."
	if err := r.Delete(); err != nil {
		t.Errorf("deleting what is gone: %v", err)
	}
	reply["query "+approvedKeyPath] = "    didle    REG_BINARY    030000000000000000000000\r\n"
	if dis, _ := r.UserDisabled(); !dis {
		t.Error("03 is disabled")
	}
	reply["query "+approvedKeyPath] = "    didle    REG_BINARY    020000000000000000000000\r\n"
	if dis, _ := r.UserDisabled(); dis {
		t.Error("02 is enabled")
	}
	for _, c := range calls {
		if strings.Contains(strings.Join(c, " "), "StartupApproved") && c[0] != "query" {
			t.Errorf("the approval key is only ever read: %v", c)
		}
	}
}
