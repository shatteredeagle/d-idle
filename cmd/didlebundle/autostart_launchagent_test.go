package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func macEnv(home string) autostartEnv {
	return autostartEnv{GOOS: "darwin", Home: home, Getenv: func(string) string { return "" },
		Exe: "/Volumes/Mac/me/Library/Application Support/didle/didle", Data: "/Volumes/D&D <x>/data"}
}

func TestLaunchAgentText(t *testing.T) {
	e := macEnv("/h")
	txt := e.launchAgentText()
	for _, want := range []string{
		"<string>app.didle.launcher</string>",
		"<string>/Volumes/Mac/me/Library/Application Support/didle/didle</string>",
		"<string>--background</string>",
		"<string>/Volumes/D&amp;D &lt;x&gt;/data</string>",
		"<key>RunAtLoad</key>\n\t<true/>",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("missing %q in\n%s", want, txt)
		}
	}
	args := launchAgentArgs(txt)
	if len(args) != 4 || args[0] != e.Exe || args[3] != e.Data {
		t.Errorf("round trip: %q", args)
	}
	if got := e.launchAgentFile(); got != pj("/h/Library/LaunchAgents/app.didle.launcher.plist") {
		t.Errorf("file %s", got)
	}
}

func TestLaunchAgentOnOffStatus(t *testing.T) {
	home := t.TempDir()
	e := macEnv(home)
	if st, err := e.status(); err != nil || st.On {
		t.Fatalf("fresh: %+v %v", st, err)
	}
	if err := e.set(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "Library", "LaunchAgents", "app.didle.launcher.plist")); err != nil {
		t.Fatal(err)
	}
	st, err := e.status()
	if err != nil || !st.On || st.Stale || !strings.Contains(st.Command, "--background") {
		t.Fatalf("on: %+v %v", st, err)
	}
	other := macEnv(home)
	other.Exe = "/elsewhere/didle"
	if st, _ := other.status(); !st.Stale {
		t.Error("another copy is not stale")
	}
	if err := e.set(false); err != nil {
		t.Fatal(err)
	}
	if err := e.set(false); err != nil { // off twice is fine
		t.Fatal(err)
	}
	if st, _ := e.status(); st.On {
		t.Error("still on")
	}
}
