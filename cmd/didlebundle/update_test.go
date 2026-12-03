package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

// sbuf is a bytes.Buffer that the update-check goroutine and the test may touch together.
type sbuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *sbuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *sbuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// updEnv is a 0.1.0 bundle on disk plus a fake release feed offering 0.2.0.
type updEnv struct {
	t      *testing.T
	d      deps
	root   string
	out    *sbuf
	errb   *sbuf
	srv    *httptest.Server
	priv   ed25519.PrivateKey
	tag    string
	m      didleupdate.Manifest
	arch   []byte
	list   atomic.Int32 // release list requests
	assets atomic.Int32 // manifest, signature and archive requests
	arcReq atomic.Int32 // archive requests
}

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	// The layout didlepack writes: everything under didle-<version>/.
	const top = "didle-0.2.0/"
	tw.WriteHeader(&tar.Header{Name: top, Typeflag: tar.TypeDir, Mode: 0o755})
	for _, dir := range []string{"bin/", "d2d/", "licenses/"} {
		tw.WriteHeader(&tar.Header{Name: top + dir, Typeflag: tar.TypeDir, Mode: 0o755})
	}
	for name, body := range files {
		tw.WriteHeader(&tar.Header{Name: top + name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(body))})
		tw.Write([]byte(body))
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

// release0_2 is a full 0.2.0 bundle; launcher is the script the new "didle" runs as.
func release0_2(t *testing.T, launcher string) []byte {
	return tarGz(t, map[string]string{"VERSION": "0.2.0\n", "SOURCE.txt": "src", "licenses/GPL.txt": "gpl",
		"bin/d2bot": "new", "bin/d2dview": "new", "d2d/d2d": "new", "didle": launcher})
}

func newUpdEnv(t *testing.T, launcher string) *updEnv {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake release is a tar.gz with shell launchers")
	}
	d, _, _, _, _ := setupMachine(t)
	e := &updEnv{t: t, d: d, root: filepath.Dir(d.Exe), out: &sbuf{}, errb: &sbuf{}, tag: "didle-v0.2.0"}
	e.d.Stdout, e.d.Stderr = e.out, e.errb
	writeFile(t, filepath.Join(e.root, "VERSION"), "0.1.0\n", 0o644)
	writeFile(t, filepath.Join(e.root, "didle"), okScript, 0o755) // the old launcher must be runnable for --rollback's self-test
	writeFile(t, filepath.Join(e.root, "data", "save", "Zapp.d2s"), "hero", 0o600)
	pub, priv, err := selfupdate.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(didleupdate.ReplaceKeys(pub))
	e.priv = priv
	e.arch = release0_2(t, launcher)
	sum := sha256.Sum256(e.arch)
	e.m = didleupdate.Manifest{Schema: didleupdate.SchemaVersion, Kind: didleupdate.Kind, Version: "0.2.0", Seq: 5,
		Issued: "2026-12-01T10:00:00Z", Channel: didleupdate.ChannelStable, Notes: "faster", MinUpdatableFrom: "0.1.0", DataSchema: 1,
		Source: didleupdate.Source{Bot: "didle-v0.2.0", Engine: "didle-v0.2.0", Offer: "SOURCE.txt"},
		Assets: []didleupdate.Asset{{OS: "linux", Arch: "x86_64", Name: "didle-0.2.0-linux-x86_64.tar.gz",
			SHA256: hex.EncodeToString(sum[:]), Size: int64(len(e.arch)), UnpackedSize: 4096}}}
	e.srv = httptest.NewServer(http.HandlerFunc(e.serve))
	t.Cleanup(e.srv.Close)
	e.d.Upd = updSeams{GOARCH: "amd64", Client: &didleupdate.Client{BaseURL: e.srv.URL, AllowInsecure: true,
		AllowHost: func(h string) bool { return h == "127.0.0.1" }}}
	e.d.Interactive = false
	e.d.Stdin = nil
	return e
}

func (e *updEnv) serve(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if strings.HasSuffix(p, "/releases") {
		e.list.Add(1)
		var as []map[string]string
		for _, n := range []string{didleupdate.ManifestName, didleupdate.SigName, e.m.Assets[0].Name} {
			as = append(as, map[string]string{"name": n, "browser_download_url": e.srv.URL + "/dl/" + n})
		}
		json.NewEncoder(w).Encode([]map[string]any{{"tag_name": e.tag, "prerelease": e.m.Channel == didleupdate.ChannelRC, "assets": as}})
		return
	}
	e.assets.Add(1)
	raw, _ := e.m.Marshal()
	switch strings.TrimPrefix(p, "/dl/") {
	case didleupdate.ManifestName:
		w.Write(raw)
	case didleupdate.SigName:
		w.Write(selfupdate.Sign(e.priv, raw))
	default:
		e.arcReq.Add(1)
		w.Write(e.arch)
	}
}

func (e *updEnv) run(args ...string) int {
	e.t.Helper()
	return run(context.Background(), args, e.d)
}

func (e *updEnv) version() string {
	b, _ := os.ReadFile(filepath.Join(e.root, "VERSION"))
	return strings.TrimSpace(string(b))
}

func (e *updEnv) dataHash() string {
	b, _ := os.ReadFile(filepath.Join(e.root, "data", "save", "Zapp.d2s"))
	return string(b)
}

const okScript = "#!/bin/sh\nexit 0\n"

func TestUpdateWithoutKeysIsNotEnabled(t *testing.T) {
	e := newUpdEnv(t, okScript)
	t.Cleanup(didleupdate.ReplaceKeys()) // an empty trusted set, as the shipped build has today
	if rc := e.run("--update"); rc != exitSetup {
		t.Fatalf("rc %d", rc)
	}
	if !strings.Contains(e.errb.String(), "updates are not enabled in this build") {
		t.Errorf("message: %s", e.errb)
	}
	if e.list.Load()+e.assets.Load() != 0 {
		t.Error("made a request without a key to verify with")
	}
}

func TestUpdateOffMakesNoRequest(t *testing.T) {
	e := newUpdEnv(t, okScript)
	g := e.d.Getenv
	e.d.Getenv = func(k string) string {
		if k == "DIDLE_UPDATE" {
			return "off"
		}
		return g(k)
	}
	if rc := e.run("--update"); rc != exitSetup || !strings.Contains(e.errb.String(), "switched off") {
		t.Fatalf("rc %d: %s", rc, e.errb)
	}
	if e.list.Load() != 0 {
		t.Error("request made with DIDLE_UPDATE=off")
	}
}

func TestUpdateCheckOnlyDownloadsNothing(t *testing.T) {
	e := newUpdEnv(t, okScript)
	if rc := e.run("--update", "--check"); rc != exitOK {
		t.Fatalf("rc %d: %s", rc, e.errb)
	}
	if !strings.Contains(e.out.String(), "0.2.0 is available") || e.arcReq.Load() != 0 {
		t.Errorf("out %q, archive requests %d", e.out, e.arcReq.Load())
	}
	if _, err := os.Stat(filepath.Join(e.root, ".upd")); err == nil {
		t.Error("--check staged something")
	}
}

func TestUpdateStagesThenAppliesAtNextStart(t *testing.T) {
	e := newUpdEnv(t, okScript)
	before := e.dataHash()
	if rc := e.run("--update"); rc != exitOK {
		t.Fatalf("rc %d: %s", rc, e.errb)
	}
	if e.version() != "0.1.0" {
		t.Fatal("--update without a yes replaced the program")
	}
	if !strings.Contains(e.out.String(), "installed the next time you start didle") {
		t.Errorf("out %q", e.out)
	}
	var restarted []string
	e.d.Upd.Restart = func(exe string, args []string) int { restarted = append([]string{exe}, args...); return 7 }
	rc := e.run("--name", "Zapp")
	if rc != 7 || len(restarted) != 3 || restarted[0] != filepath.Join(e.root, "didle") || restarted[1] != "--name" {
		t.Fatalf("rc %d restart %v: %s", rc, restarted, e.errb)
	}
	if e.version() != "0.2.0" || e.dataHash() != before {
		t.Errorf("version %s, data %q", e.version(), e.dataHash())
	}
	if !strings.Contains(e.out.String(), "updated 0.1.0 -> 0.2.0") {
		t.Errorf("out %q", e.out)
	}
	var st updState
	b, err := os.ReadFile(filepath.Join(e.root, "data", "update", "state.json"))
	if err != nil || json.Unmarshal(b, &st) != nil || st.Seq != 5 || st.Version != "0.2.0" || st.Applied == nil || st.Applied.From != "0.1.0" {
		t.Fatalf("state %s %v", b, err)
	}
	// a second start has nothing to apply and does not restart
	restarted = nil
	e.d.Upd.Restart = func(string, []string) int { t.Error("restarted with nothing staged"); return 1 }
	if done, _ := newUpdater(e.d, e.root, filepath.Join(e.root, "data"), Settings{}, "linux").startupApply(nil); done {
		t.Error("applied twice")
	}
}

func TestUpdateInstallNowOnYes(t *testing.T) {
	e := newUpdEnv(t, okScript)
	e.d.Stdin, e.d.Interactive = strings.NewReader("y\n"), true
	if rc := e.run("--update"); rc != exitOK {
		t.Fatalf("rc %d: %s", rc, e.errb)
	}
	if e.version() != "0.2.0" || !strings.Contains(e.out.String(), "start didle again") {
		t.Errorf("version %s out %q", e.version(), e.out)
	}
	// no is the default
	e2 := newUpdEnv(t, okScript)
	e2.d.Stdin, e2.d.Interactive = strings.NewReader("\n"), true
	if rc := e2.run("--update"); rc != exitOK || e2.version() != "0.1.0" {
		t.Errorf("rc %d version %s", rc, e2.version())
	}
}

func TestFailedSelfTestRollsBackAndOldKeepsRunning(t *testing.T) {
	e := newUpdEnv(t, "#!/bin/sh\necho broken >&2\nexit 1\n")
	before := e.dataHash()
	if rc := e.run("--update"); rc != exitOK {
		t.Fatal(e.errb)
	}
	e.d.Upd.Restart = func(string, []string) int { t.Error("restarted into a broken version"); return 1 }
	done, _ := newUpdater(e.d, e.root, filepath.Join(e.root, "data"), Settings{}, "linux").startupApply(nil)
	if done {
		t.Error("the start was taken over after a failed update")
	}
	if e.version() != "0.1.0" || e.dataHash() != before {
		t.Errorf("version %s data %q", e.version(), e.dataHash())
	}
	if !strings.Contains(e.errb.String(), "rolled back") {
		t.Errorf("stderr %q", e.errb)
	}
	if _, err := os.Stat(filepath.Join(e.root, ".upd", "READY.json")); err == nil {
		t.Error("READY.json left: the failed update would retry at every start")
	}
}

func TestRollbackAndCleanUpdate(t *testing.T) {
	e := newUpdEnv(t, okScript)
	e.d.Stdin, e.d.Interactive = strings.NewReader("y\n"), true
	if rc := e.run("--update"); rc != exitOK || e.version() != "0.2.0" {
		t.Fatalf("rc %d version %s: %s", rc, e.version(), e.errb)
	}
	if rc := e.run("--rollback"); rc != exitOK || e.version() != "0.1.0" {
		t.Fatalf("rollback rc %d version %s: %s", rc, e.version(), e.errb)
	}
	if rc := e.run("--clean-update"); rc != exitOK {
		t.Fatal(e.errb)
	}
	if _, err := os.Stat(filepath.Join(e.root, ".upd")); err == nil {
		t.Error(".upd survived --clean-update")
	}
	if rc := e.run("--rollback"); rc != exitOK || !strings.Contains(e.out.String(), "nothing to roll back") {
		t.Errorf("rc %d out %q", rc, e.out)
	}
}

func TestRollbackNeedsTheLock(t *testing.T) {
	e := newUpdEnv(t, okScript)
	release, err := AcquireLock(filepath.Join(e.root, "data", "didle.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for _, f := range []string{"--rollback", "--clean-update"} {
		if rc := e.run(f); rc != exitSetup {
			t.Errorf("%s rc %d", f, rc)
		}
	}
}

func TestDowngradeFloorRefused(t *testing.T) {
	e := newUpdEnv(t, okScript)
	writeFile(t, filepath.Join(e.root, "data", "update", "state.json"), `{"seq": 99, "version": "0.1.5"}`, 0o600)
	if rc := e.run("--update"); rc != exitFail || !strings.Contains(e.errb.String(), "downgrade") {
		t.Fatalf("rc %d: %s", rc, e.errb)
	}
	if e.arcReq.Load() != 0 {
		t.Error("downloaded a refused release")
	}
}

func TestUpToDateAndChannel(t *testing.T) {
	e := newUpdEnv(t, okScript)
	writeFile(t, filepath.Join(e.root, "VERSION"), "0.2.0\n", 0o644)
	if rc := e.run("--update"); rc != exitOK || !strings.Contains(e.out.String(), "up to date") {
		t.Errorf("rc %d out %q err %q", rc, e.out, e.errb)
	}
	// a release candidate is refused unless the setting asks for it
	e = newUpdEnv(t, okScript)
	e.m.Channel, e.tag = didleupdate.ChannelRC, "didle-v0.2.0-rc1"
	if rc := e.run("--update", "--check"); rc != exitOK || strings.Contains(e.out.String(), "available") {
		t.Errorf("hidden rc: rc %d out %q err %q", rc, e.out, e.errb)
	}
	writeFile(t, filepath.Join(e.root, "data", "didle.json"), `{"schema":1,"update_channel":"rc"}`, 0o600)
	if rc := e.run("--update", "--check"); rc != exitOK || !strings.Contains(e.out.String(), "[release candidate]") {
		t.Errorf("rc channel: rc %d out %q err %q", rc, e.out, e.errb)
	}
}

func TestSelfTestCommand(t *testing.T) {
	e := newUpdEnv(t, okScript)
	if rc := e.run("--selftest-update", "0.1.0"); rc != exitOK || !strings.Contains(e.out.String(), "didle ") {
		t.Errorf("rc %d out %q err %q", rc, e.out, e.errb)
	}
	if rc := e.run("--selftest-update", "0.9.9"); rc != exitFail {
		t.Errorf("wrong version passed: rc %d", rc)
	}
	writeFile(t, filepath.Join(e.root, "data", "didle.json"), `{"schema":99}`, 0o600)
	if rc := e.run("--selftest-update", "0.1.0"); rc != exitSetup {
		t.Errorf("newer settings schema passed: rc %d", rc)
	}
}

func TestUpdateCommandsAreExclusive(t *testing.T) {
	e := newUpdEnv(t, okScript)
	if rc := e.run("--update", "--rollback"); rc != exitSetup {
		t.Errorf("rc %d", rc)
	}
}

func TestUpdateCheckSettingOnlyMessages(t *testing.T) {
	for _, on := range []bool{false, true} {
		e := newUpdEnv(t, okScript)
		fr := newFake()
		e.d.NewRunner = func(string) Runner { return fr }
		game := filepath.Join(t.TempDir(), "g")
		writeFile(t, filepath.Join(game, "d2data.mpq"), "MPQ\x1adata-data", 0o644)
		writeFile(t, filepath.Join(game, "Patch_D2.mpq"), "MPQ\x1apatch-114d", 0o644)
		set := map[string]any{"schema": 1, "game": game, "name": "Zapp", "update_check": on}
		b, _ := json.Marshal(set)
		writeFile(t, filepath.Join(e.root, "data", "didle.json"), string(b), 0o600)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan int, 1)
		go func() { done <- run(ctx, nil, e.d) }()
		waitFor(t, func() bool { return strings.HasSuffix(fr.events(), "start d2bot") })
		if on {
			waitFor(t, func() bool { return strings.Contains(e.out.String(), "Update 0.2.0 is available: run didle --update") })
		} else {
			time.Sleep(50 * time.Millisecond)
		}
		cancel()
		if rc := <-done; rc != exitOK {
			t.Fatalf("rc %d: %s", rc, e.errb)
		}
		if got, want := e.list.Load() > 0, on; got != want {
			t.Errorf("update_check=%v: list requests %d", on, e.list.Load())
		}
		if e.arcReq.Load() != 0 {
			t.Error("the startup check downloaded the archive")
		}
		if _, err := os.Stat(filepath.Join(e.root, ".upd")); err == nil {
			t.Error("the startup check staged an update")
		}
	}
}

func TestSettingsUpdateFields(t *testing.T) {
	if _, err := (Settings{Game: "x", UpdateChannel: "beta"}).ValidateFolder(); err == nil {
		t.Error("unknown update_channel accepted")
	}
	s, err := (Settings{Game: "x", UpdateChannel: "rc"}).ValidateFolder()
	if err != nil || s.UpdateCheck {
		t.Errorf("%+v %v", s, err)
	}
}

func TestSwapHelperAppliesAndRollsBack(t *testing.T) {
	e := newUpdEnv(t, okScript)
	if rc := e.run("--update"); rc != exitOK {
		t.Fatal(e.errb)
	}
	if rc := helperMain(e.d, e.root, "linux", false); rc != exitOK || e.version() != "0.2.0" {
		t.Fatalf("rc %d version %s: %s", rc, e.version(), e.errb)
	}
	if rc := helperMain(e.d, e.root, "linux", true); rc != exitOK || e.version() != "0.1.0" {
		t.Fatalf("rollback rc %d version %s: %s", rc, e.version(), e.errb)
	}
}

// The published 0.1.2 bundles carry "bundle 0.1.2" on line 1 of VERSION; the launcher must still read 0.1.2.
func TestInstalledToleratesBundlePrefix(t *testing.T) {
	e := newUpdEnv(t, okScript)
	writeFile(t, filepath.Join(e.root, "VERSION"), "bundle 0.1.0\nd2d-commit x\nbot-commit y\n", 0o644)
	if rc := e.run("--selftest-update", "0.1.0"); rc != exitOK {
		t.Errorf("rc %d out %q err %q", rc, e.out, e.errb)
	}
}
