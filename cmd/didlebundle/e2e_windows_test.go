//go:build windows

package main

// Native Windows update chain with REAL launchers (card wincheck). e2e_real_test.go skips on Windows because its
// fixture is a tar.gz; this one serves a ZIP and swaps a real folder with the real running launcher, which is the
// part nothing had run on Windows: the running exe cannot be renamed, so the swap is delegated to the temp-copy
// helper (`didle --swap-from`), a real process started by the real launcher.
//
// Inputs (environment, because the box has no Go toolchain; cross-build both launchers on Linux):
//   DIDLE_E2E_OLD, DIDLE_E2E_NEW  paths of didle.exe built with -X main.bundleVersion=0.1.0 and 0.2.0
//   DIDLE_E2E_GAME                optional: a folder with the real game files. Unset, the test writes stand-in .mpq files
//                                 (right header and size, no game content) and passes --ignore-version
//   DIDLE_E2E_DIR                 optional parent for the install folders (default: the test temp folder)

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

type winEnv struct {
	t      *testing.T
	root   string
	game   string
	priv   ed25519.PrivateKey
	tag    string
	m      didleupdate.Manifest
	arch   []byte
	d      deps
	out    *sbuf
	errb   *sbuf
	oldExe []byte
	newExe []byte
}

// standInGame writes the files the launcher's game check wants with the MPQ header and the minimum size and no
// game content (the check reads only the header and the size; --ignore-version covers the Patch_D2.mpq hash).
func standInGame(t *testing.T, parent string) string {
	t.Helper()
	dir := filepath.Join(parent, "standin-game")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"d2data.mpq", "d2exp.mpq", "d2char.mpq", "Patch_D2.mpq"} {
		f, err := os.Create(filepath.Join(dir, n))
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte("MPQ\x1a"))
		size := int64(100_000_100)
		if n == "Patch_D2.mpq" {
			size = 1_000_100
		}
		if err := f.Truncate(size); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	return dir
}

func winEnvFile(t *testing.T, name string) []byte {
	t.Helper()
	p := os.Getenv(name)
	if p == "" {
		t.Skipf("%s not set", name)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func winRelease(t *testing.T, newExe []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, body []byte) {
		w, err := zw.Create("didle-0.2.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(body)
	}
	add("VERSION", []byte("0.2.0\n"))
	add("SOURCE.txt", []byte("src"))
	add("licenses/GPL.txt", []byte("gpl"))
	add("bin/d2bot.exe", []byte("new"))
	add("bin/d2dview.exe", []byte("new"))
	add("d2d/d2d.exe", []byte("new"))
	add("didle.exe", newExe)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newWinEnv(t *testing.T) *winEnv {
	t.Helper()
	oldExe, newExe := winEnvFile(t, "DIDLE_E2E_OLD"), winEnvFile(t, "DIDLE_E2E_NEW")
	parent := os.Getenv("DIDLE_E2E_DIR")
	if parent == "" {
		parent = t.TempDir()
	} else {
		parent, _ = os.MkdirTemp(parent, "inst")
		t.Cleanup(func() { os.RemoveAll(parent) })
	}
	root := filepath.Join(parent, "didle test ü") // a space and a non-ASCII letter (the 0.1.2 installer break)
	game := os.Getenv("DIDLE_E2E_GAME")
	if game == "" {
		game = standInGame(t, parent)
	}
	e := &winEnv{t: t, root: root, game: game, tag: "didle-v0.2.0", oldExe: oldExe, newExe: newExe,
		out: &sbuf{}, errb: &sbuf{}}
	writeFile(t, filepath.Join(root, "didle.exe"), string(oldExe), 0o755)
	for _, f := range []string{"bin/d2bot.exe", "bin/d2dview.exe", "d2d/d2d.exe"} {
		writeFile(t, filepath.Join(root, filepath.FromSlash(f)), "old", 0o755)
	}
	writeFile(t, filepath.Join(root, "licenses", "GPL.txt"), "gpl", 0o644)
	writeFile(t, filepath.Join(root, "SOURCE.txt"), "src", 0o644)
	writeFile(t, filepath.Join(root, "VERSION"), "0.1.0\n", 0o644)
	writeFile(t, filepath.Join(root, "data", "save", "Zapp.d2s"), "hero", 0o600)
	pub, priv, err := selfupdate.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(didleupdate.ReplaceKeys(pub))
	e.priv = priv
	e.arch = winRelease(t, newExe)
	e.mkManifest()
	srv := httptest.NewServer(http.HandlerFunc(e.serve))
	t.Cleanup(srv.Close)
	e.d = realDeps()
	e.d.Stdout, e.d.Stderr = e.out, e.errb
	e.d.Exe = filepath.Join(root, "didle.exe")
	e.d.Interactive, e.d.Stdin = false, nil
	e.d.GOOS = "windows"
	e.d.Upd = updSeams{Client: &didleupdate.Client{BaseURL: srv.URL, AllowInsecure: true,
		AllowHost: func(h string) bool { return h == "127.0.0.1" }}}
	return e
}

func (e *winEnv) mkManifest() {
	sum := sha256.Sum256(e.arch)
	e.m = didleupdate.Manifest{Schema: didleupdate.SchemaVersion, Kind: didleupdate.Kind, Version: "0.2.0", Seq: 5,
		Issued: "2026-12-01T10:00:00Z", Channel: didleupdate.ChannelStable, Notes: "faster", MinUpdatableFrom: "0.1.0", DataSchema: 1,
		Source: didleupdate.Source{Bot: "didle-v0.2.0", Engine: "didle-v0.2.0", Offer: "SOURCE.txt"},
		Assets: []didleupdate.Asset{{OS: "windows", Arch: "x86_64", Name: "didle-0.2.0-windows-x86_64.zip",
			SHA256: hex.EncodeToString(sum[:]), Size: int64(len(e.arch)), UnpackedSize: int64(len(e.newExe)) + 4096}}}
}

func (e *winEnv) serve(w http.ResponseWriter, r *http.Request) {
	base := "http://" + r.Host
	p := r.URL.Path
	if strings.HasSuffix(p, "/releases") {
		var as []map[string]string
		for _, n := range []string{didleupdate.ManifestName, didleupdate.SigName, e.m.Assets[0].Name} {
			as = append(as, map[string]string{"name": n, "browser_download_url": base + "/dl/" + n})
		}
		json.NewEncoder(w).Encode([]map[string]any{{"tag_name": e.tag, "prerelease": e.m.Channel == didleupdate.ChannelRC, "assets": as}})
		return
	}
	raw, _ := e.m.Marshal()
	switch strings.TrimPrefix(p, "/dl/") {
	case didleupdate.ManifestName:
		w.Write(raw)
	case didleupdate.SigName:
		w.Write(selfupdate.Sign(e.priv, raw))
	default:
		w.Write(e.arch)
	}
}

func (e *winEnv) version() string {
	b, _ := os.ReadFile(filepath.Join(e.root, "VERSION"))
	return strings.TrimSpace(string(b))
}

func (e *winEnv) hero() string {
	b, _ := os.ReadFile(filepath.Join(e.root, "data", "save", "Zapp.d2s"))
	return string(b)
}

func (e *winEnv) staged() bool {
	_, err := os.Stat(filepath.Join(e.root, ".upd", "READY.json"))
	return err == nil
}

func (e *winEnv) stage() int {
	return run(context.Background(), []string{"--update"}, e.d)
}

// launcher runs the REAL didle.exe of the install and returns its combined output.
func (e *winEnv) launcher(args ...string) (string, error) {
	all := append([]string{"--data", filepath.Join(e.root, "data")}, args...)
	c := exec.Command(filepath.Join(e.root, "didle.exe"), all...)
	b, err := c.CombinedOutput()
	return string(b), err
}

func (e *winEnv) waitVersion(want string, d time.Duration) bool {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
		if e.version() == want {
			return true
		}
	}
	return false
}

func helperLeftovers() []string {
	m, _ := filepath.Glob(filepath.Join(os.TempDir(), "didle-swap-*.exe"))
	return m
}

// newHelperCopies waits up to 20 s for the helper copies that did not exist before the test to disappear (the
// helper schedules its own deletion a few seconds after it exits) and returns what is still there.
func newHelperCopies(pre []string) []string {
	was := map[string]bool{}
	for _, p := range pre {
		was[p] = true
	}
	var left []string
	for i := 0; i < 40; i++ {
		left = left[:0]
		for _, p := range helperLeftovers() {
			if !was[p] {
				left = append(left, p)
			}
		}
		if len(left) == 0 {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return left
}

func TestWinRealSwapChain(t *testing.T) {
	e := newWinEnv(t)
	before := e.hero()
	pre := helperLeftovers()
	t0 := time.Now()
	if rc := e.stage(); rc != exitOK || !e.staged() {
		t.Fatalf("stage rc %d: %s %s", rc, e.out, e.errb)
	}
	t.Logf("staged the real zip in %v", time.Since(t0))
	if e.version() != "0.1.0" {
		t.Fatal("the stage alone changed the install")
	}
	// the real old launcher starts, finds the stage, cannot rename itself, delegates to the helper and exits
	t0 = time.Now()
	out, err := e.launcher("--console", "--game", e.game, "--ignore-version", "--name", "Zapp", "--class", "4")
	t.Logf("old launcher returned in %v err=%v out=%q", time.Since(t0), err, out)
	if !strings.Contains(out, "finishing the update in a helper process") {
		t.Fatalf("the real launcher did not delegate: %q", out)
	}
	if !e.waitVersion("0.2.0", 40*time.Second) {
		t.Fatalf("the helper did not finish within 40 s; version %s", e.version())
	}
	t.Logf("helper finished %v after the launcher exit", time.Since(t0))
	time.Sleep(3 * time.Second)
	if v, err := e.launcher("--version"); err != nil || !strings.Contains(v, "0.2.0") {
		t.Fatalf("new launcher: %v %q", err, v)
	}
	if left := newHelperCopies(pre); len(left) > 0 {
		t.Errorf("the update left helper copies in the temp folder: %v", left)
	}
	if _, err := os.Stat(filepath.Join(e.root, ".upd", swapResultName)); err == nil {
		t.Error("a successful swap left .upd\\last-swap.json")
	}
	if e.hero() != before {
		t.Fatal("hero save changed")
	}
	var st updState
	b, err := os.ReadFile(filepath.Join(e.root, "data", "update", "state.json"))
	if err != nil || json.Unmarshal(b, &st) != nil || st.Seq != 5 || st.Version != "0.2.0" {
		t.Fatalf("floor %s %v", b, err)
	}
	// up to date
	if rc := e.stage(); rc != exitOK || e.staged() || !strings.Contains(e.out.String(), "up to date") {
		t.Fatalf("second update rc %d: %s %s", rc, e.out, e.errb)
	}
	// rollback by the real new launcher: the helper path again
	out, err = e.launcher("--rollback")
	t.Logf("rollback returned err=%v out=%q", err, out)
	if !e.waitVersion("0.1.0", 40*time.Second) {
		t.Fatalf("rollback did not finish; version %s: %s", e.version(), out)
	}
	time.Sleep(3 * time.Second)
	if v, err := e.launcher("--version"); err != nil || !strings.Contains(v, "0.1.0") {
		t.Fatalf("old launcher after rollback: %v %q", err, v)
	}
	if e.hero() != before {
		t.Fatal("hero save changed by the rollback")
	}
	if out, err := e.launcher("--clean-update"); err != nil {
		t.Fatalf("clean: %v %s", err, out)
	}
	if ents, _ := os.ReadDir(filepath.Join(e.root, ".upd")); len(ents) > 0 {
		t.Fatalf(".upd not empty after --clean-update: %v", ents)
	}
	if left := newHelperCopies(pre); len(left) > 0 {
		t.Errorf("the rollback left helper copies in the temp folder: %v", left)
	}
}

// A file held open inside d2d\ blocks the rename of that folder (what an Explorer window, a scanner or a running d2d
// does): the swap must roll back and leave the old install intact, and work once the handle is closed.
func TestWinRealSwapWithLockedFolder(t *testing.T) {
	e := newWinEnv(t)
	pre := helperLeftovers()
	if rc := e.stage(); rc != exitOK || !e.staged() {
		t.Fatalf("stage rc %d: %s %s", rc, e.out, e.errb)
	}
	hold, err := os.Open(filepath.Join(e.root, "d2d", "d2d.exe"))
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"--console", "--game", e.game, "--ignore-version", "--name", "Zapp", "--class", "4"}
	out, _ := e.launcher(args...)
	t.Logf("launcher with a held file: %q", out)
	// the helper retries 20 x 500 ms per rename, then rolls back
	time.Sleep(20 * time.Second)
	b, _ := os.ReadFile(filepath.Join(e.root, "d2d", "d2d.exe"))
	t.Logf("d2d.exe content while held: %q; staged still: %v", b, e.staged())
	var left []string
	filepath.WalkDir(filepath.Join(e.root, ".upd"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			left = append(left, strings.TrimPrefix(p, e.root))
		}
		return nil
	})
	t.Logf(".upd files after the failed swap: %v", left)
	if v := e.version(); v != "0.1.0" {
		t.Fatalf("a held file did not stop the swap: version %s", v)
	}
	// the failed helper must not be silent: a result file, and the next start says what happened
	var res swapResult
	if b, err := os.ReadFile(filepath.Join(e.root, ".upd", swapResultName)); err != nil || json.Unmarshal(b, &res) != nil || res.OK || res.Step != "swap" || res.Error == "" {
		t.Fatalf("no failure record after the failed swap: %s %v", b, err)
	}
	t.Logf("last-swap.json: %+v", res)
	if out, _ := e.launcher("--version"); !strings.Contains(out, "0.1.0") {
		t.Fatalf("version: %q", out)
	}
	out, _ = e.launcher("--check", "--game", e.game, "--ignore-version")
	if !strings.Contains(out, "did not finish") || !strings.Contains(out, "--clean-update") || !strings.Contains(out, res.Error) {
		t.Fatalf("the next start does not say that the update failed: %q", out)
	}
	if left := newHelperCopies(pre); len(left) > 0 {
		t.Errorf("the failed helper left its copy in the temp folder: %v", left)
	}
	hold.Close()
	// what the message says: run --update again; then the next start applies it
	e.out, e.errb = &sbuf{}, &sbuf{}
	e.d.Stdout, e.d.Stderr = e.out, e.errb
	if rc := e.stage(); rc != exitOK {
		t.Fatalf("second stage rc %d: %s %s", rc, e.out, e.errb)
	}
	out, _ = e.launcher(args...)
	t.Logf("launcher after closing the handle: %q", out)
	if !e.waitVersion("0.2.0", 40*time.Second) {
		t.Fatalf("no update after the handle closed; version %s", e.version())
	}
	if e.hero() != "hero" {
		t.Fatal("hero changed")
	}
	if _, err := os.Stat(filepath.Join(e.root, ".upd", swapResultName)); err == nil {
		t.Error("the successful swap left the failure record")
	}
}

func TestWinRefusals(t *testing.T) {
	tamper := func(e *winEnv) { e.arch[len(e.arch)/2] ^= 0xff }
	cases := []struct {
		name string
		mut  func(e *winEnv)
		want string
		ok   bool
	}{
		{"tampered archive", tamper, "does not match the signed manifest", false},
		{"signed by another key", func(e *winEnv) {
			_, other, _ := selfupdate.GenerateKey(rand.Reader)
			e.priv = other
		}, "not signed by the d.idle release key", false},
		{"tag of another version", func(e *winEnv) { e.tag = "didle-v0.3.0" }, "does not match release tag", false},
		{"rc tag with a stable manifest", func(e *winEnv) {
			writeFile(t, filepath.Join(e.root, "data", "didle.json"), `{"schema": 1, "update_channel": "rc"}`, 0o600)
			e.tag = "didle-v0.2.0-rc1"
		}, "does not match release tag", false},
		{"truncated download", func(e *winEnv) { e.m.Assets[0].Size += 1000 }, "truncated", false},
		{"oversize download", func(e *winEnv) { e.m.Assets[0].Size -= 100 }, "download failed", false},
		{"installed is newer", func(e *winEnv) { writeFile(t, filepath.Join(e.root, "VERSION"), "0.3.0\n", 0o644) }, "up to date", true},
		{"below the floor", func(e *winEnv) {
			writeFile(t, filepath.Join(e.root, "data", "update", "state.json"), `{"seq": 9, "version": "0.2.0"}`, 0o600)
		}, "downgrade", false},
		{"installed too old", func(e *winEnv) { e.m.MinUpdatableFrom = "0.1.5" }, "too old", false},
		{"rc release, stable install", func(e *winEnv) { e.m.Channel = didleupdate.ChannelRC }, "no release found", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newWinEnv(t)
			tc.mut(e)
			wantV := e.version()
			rc := e.stage()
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
			if e.staged() || e.version() != wantV || e.hero() != "hero" {
				t.Fatalf("install touched: staged %v version %s", e.staged(), e.version())
			}
			if _, err := os.Stat(filepath.Join(e.root, ".upd", "new")); err == nil {
				t.Fatal("a stage folder was left behind")
			}
		})
	}
}
