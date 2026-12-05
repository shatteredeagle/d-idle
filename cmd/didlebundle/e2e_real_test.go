package main

// End-to-end update chain with the REAL launcher binary (card releasepath). The fixture feed, the throwaway key and the
// real filesystem are the seams update_test.go already uses; what is real here is the launcher: the old and the new
// version are real compiled `didle` programs, so the swap runs the new one's real `--selftest-update`, the restart
// starts the new real launcher, and `--rollback` self-tests the real old one. It is what a person's machine does after
// the download, minus the network and the production key (the production client has no test hook on purpose).
//
// The binaries come from the environment (DIDLE_E2E_OLD, DIDLE_E2E_NEW: paths of launchers built with
// -X main.bundleVersion=0.1.0 and 0.2.0) so the same test binary can be cross-built and run on a machine without Go
// (the macOS minis); without them the test builds both with the local Go toolchain.

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

func e2eLauncher(t *testing.T, envName, version string) string {
	t.Helper()
	if p := os.Getenv(envName); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("no go toolchain and %s not set", envName)
	}
	out := filepath.Join(t.TempDir(), "didle")
	c := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", "-X main.bundleVersion="+version, "-o", out, ".")
	c.Env = append(os.Environ(), "CGO_ENABLED=0")
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// e2eEnv is newUpdEnv with real launchers on both sides and the asset named for this machine.
func e2eEnv(t *testing.T) *updEnv {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("tar.gz fixture")
	}
	oldBin, newBin := e2eLauncher(t, "DIDLE_E2E_OLD", "0.1.0"), e2eLauncher(t, "DIDLE_E2E_NEW", "0.2.0")
	e := newUpdEnv(t, newBin)
	writeFile(t, filepath.Join(e.root, "didle"), oldBin, 0o755)
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x86_64"
	}
	e.d.GOOS = runtime.GOOS
	e.d.Upd.GOARCH = runtime.GOARCH
	e.m.Assets[0].OS, e.m.Assets[0].Arch = runtime.GOOS, arch
	e.m.Assets[0].Name = "didle-0.2.0-" + runtime.GOOS + "-" + arch + ".tar.gz"
	return e
}

func (e *updEnv) staged() bool {
	_, err := os.Stat(filepath.Join(e.root, ".upd", "READY.json"))
	return err == nil
}

func TestE2ERealLauncherChain(t *testing.T) {
	e := e2eEnv(t)
	before := e.dataHash()
	if rc := e.run("--update"); rc != exitOK || !e.staged() {
		t.Fatalf("rc %d staged %v: %s %s", rc, e.staged(), e.out, e.errb)
	}
	if e.version() != "0.1.0" {
		t.Fatal("the stage alone changed the install")
	}
	// the next start applies it: real self-test of the real new launcher, then the real new launcher is started
	var restartedWith []string
	e.d.Upd.Restart = func(exe string, args []string) int {
		restartedWith = append([]string{exe}, args...)
		return restartAsChild(exe, []string{"--version"})
	}
	done, code := newUpdater(e.d, e.root, filepath.Join(e.root, "data"), Settings{}, runtime.GOOS).startupApply([]string{"--console"})
	if !done || code != exitOK {
		t.Fatalf("done %v code %d: %s", done, code, e.errb)
	}
	if len(restartedWith) == 0 || filepath.Base(restartedWith[0]) != "didle" {
		t.Fatalf("restart %v", restartedWith)
	}
	if e.version() != "0.2.0" || e.dataHash() != before {
		t.Fatalf("version %s data %q", e.version(), e.dataHash())
	}
	if out, err := exec.Command(filepath.Join(e.root, "didle"), "--version").CombinedOutput(); err != nil || !strings.Contains(string(out), "0.2.0") {
		t.Fatalf("new launcher --version: %v %q", err, out)
	}
	st, err := newUpdater(e.d, e.root, filepath.Join(e.root, "data"), Settings{}, runtime.GOOS).loadState()
	if err != nil || st.Seq != 5 || st.Version != "0.2.0" {
		t.Fatalf("floor %+v %v", st, err)
	}
	// the same release again: not newer
	if rc := e.run("--update"); rc != exitOK || e.staged() || !strings.Contains(e.out.String(), "up to date") {
		t.Fatalf("second update rc %d: %s %s", rc, e.out, e.errb)
	}
	// real rollback: the old launcher is self-tested, the old files and the data come back
	if rc := e.run("--rollback"); rc != exitOK {
		t.Fatalf("rollback rc %d: %s", rc, e.errb)
	}
	if e.version() != "0.1.0" || e.dataHash() != before {
		t.Fatalf("after rollback: version %s data %q", e.version(), e.dataHash())
	}
	if out, err := exec.Command(filepath.Join(e.root, "didle"), "--version").CombinedOutput(); err != nil || !strings.Contains(string(out), "0.1.0") {
		t.Fatalf("old launcher after rollback: %v %q", err, out)
	}
	// the floor is not lowered by a rollback: 0.2.0 seq 5 is no longer offered as an "update" over itself... it is
	// newer than 0.1.0 but the floor allows seq 5 again (same seq is not below the floor), so a person can re-update.
	if rc := e.run("--clean-update"); rc != exitOK {
		t.Fatalf("clean rc %d: %s", rc, e.errb)
	}
	if _, err := os.Stat(filepath.Join(e.root, ".upd")); err == nil {
		if ents, _ := os.ReadDir(filepath.Join(e.root, ".upd")); len(ents) > 0 {
			t.Fatalf(".upd not empty after --clean-update: %v", ents)
		}
	}
}

// The refusals, through the real command: each leaves the install and its data untouched and stages nothing.
func TestE2ERefusals(t *testing.T) {
	tamper := func(e *updEnv) { e.arch[len(e.arch)/2] ^= 0xff } // served bytes differ from the signed hash
	cases := []struct {
		name string
		mut  func(e *updEnv)
		want string // substring of stderr (or stdout when wantOK)
		ok   bool   // exit 0 with a calm message
	}{
		{"tampered archive", tamper, "does not match the signed manifest", false},
		{"signed by another key", func(e *updEnv) {
			_, other := newKeyPair(t)
			e.priv = other
		}, "not signed by the d.idle release key", false},
		{"tag of another version", func(e *updEnv) { e.tag = "didle-v0.3.0" }, "does not match release tag", false},
		{"rc tag with a stable manifest", func(e *updEnv) { rcInstall(t, e); e.tag = "didle-v0.2.0-rc1" }, "does not match release tag", false},
		{"truncated download (signed size larger than served)", func(e *updEnv) { e.m.Assets[0].Size += 1000 }, "truncated", false},
		{"oversize download (signed size smaller than served)", func(e *updEnv) { e.m.Assets[0].Size -= 100 }, "download failed", false},
		{"installed is newer", func(e *updEnv) { writeFile(t, filepath.Join(e.root, "VERSION"), "0.3.0\n", 0o644) }, "up to date", true},
		{"below the floor of an earlier accepted release", func(e *updEnv) {
			writeFile(t, filepath.Join(e.root, "data", "update", "state.json"), `{"seq": 9, "version": "0.2.0"}`, 0o600)
		}, "downgrade", false},
		{"installed too old for this release", func(e *updEnv) { e.m.MinUpdatableFrom = "0.1.5" }, "too old", false},
		// the prerelease flag hides an rc from a stable install: the calm "nothing found", never an offer
		{"rc release, stable install", func(e *updEnv) { e.m.Channel = didleupdate.ChannelRC }, "no release found", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := e2eEnv(t)
			before := e.dataHash()
			tc.mut(e)
			wantV := e.version() // the mutation may set the installed version; nothing may change it
			rc := e.run("--update")
			if tc.ok != (rc == exitOK) {
				t.Fatalf("rc %d: %s %s", rc, e.out, e.errb)
			}
			got := e.errb.String()
			if tc.ok {
				got = e.out.String()
			}
			if !strings.Contains(got, tc.want) {
				t.Fatalf("want %q in %q", tc.want, got)
			}
			if e.staged() || e.version() != wantV || e.dataHash() != before {
				t.Fatalf("install touched: staged %v version %s", e.staged(), e.version())
			}
			if _, err := os.Stat(filepath.Join(e.root, ".upd", "new")); err == nil {
				t.Fatal("a stage folder was left behind")
			}
		})
	}
}

func newKeyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := selfupdate.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

// rcInstall switches the install to the rc channel (data/didle.json, what the dashboard setting writes).
func rcInstall(t *testing.T, e *updEnv) {
	t.Helper()
	writeFile(t, filepath.Join(e.root, "data", "didle.json"), `{"schema": 1, "update_channel": "rc"}`, 0o600)
}
