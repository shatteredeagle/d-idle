package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"d2lod-bot/internal/selfupdate"
)

// A reload request stops the running release without blaming it and starts the selection again; the container (the
// shim) stays up. The second start picks up a release installed meanwhile.
func TestReloadRestartsOnNewSelection(t *testing.T) {
	r := newRig(t)
	r.b.Policy = DevPolicy()
	var reload bool
	r.b.Reload = func() bool { x := reload; reload = false; return x }
	n := 0
	r.b.Clock = clockFunc{r.clk, func() {
		n++
		if n == 5 { // while the base runs: a new release arrives and the shim is told to reload
			r.pendingUpdate("0.4.0", "")
			reload = true
		}
		if n == 80 {
			r.stop = true
		}
	}}
	code := r.b.Run()
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got := strings.Join(r.run.started, ","); got != "0.3.0,0.4.0" {
		t.Fatalf("started %s", got)
	}
	st, _ := r.layout.LoadState()
	if len(st.Bad) != 0 {
		t.Fatalf("a reload must not mark anything bad: %+v", st)
	}
}

type clockFunc struct {
	*fakeClock
	on func()
}

func (c clockFunc) Sleep(d time.Duration) { c.fakeClock.Sleep(d); c.on() }

// Dev policy: no probes (there may be no hero), but 15 s of staying up still confirms, and a crash is rolled back.
func TestDevPolicyConfirmsWithoutProbesAndRollsBackCrash(t *testing.T) {
	r := newRig(t)
	r.b.Policy = DevPolicy()
	r.probe.apiAfter, r.probe.tickAfter, r.probe.watch = -1, -1, false // nothing answers
	r.pendingUpdate("0.4.0", "0.3.5")
	r.run.scripts["0.4.0"] = []script{{}}
	r.clk.Sleep(0)
	n := 0
	r.b.Clock = clockFunc{r.clk, func() {
		n++
		if n > 40 {
			r.stop = true
		}
	}}
	r.b.Run()
	st, _ := r.layout.LoadState()
	if st.Good != "0.4.0" || st.Pending != "" {
		t.Fatalf("not confirmed with dev policy: %+v", st)
	}

	// a build that dies after 3 s is rolled back to the previous one
	r2 := newRig(t)
	r2.b.Policy = DevPolicy()
	r2.pendingUpdate("0.4.0", "0.3.5")
	r2.run.scripts["0.4.0"] = []script{{exitAfter: 3 * time.Second, code: 1}}
	m := 0
	r2.b.Clock = clockFunc{r2.clk, func() {
		m++
		if m > 60 {
			r2.stop = true
		}
	}}
	r2.b.Run()
	if got := strings.Join(r2.run.started, ","); got != "0.4.0,0.3.5" {
		t.Fatalf("started %s", got)
	}
}

func TestDevCommandsRefuseOnNormalImage(t *testing.T) {
	t.Setenv("DIDLE_DEV", "")
	var out bytes.Buffer
	if code := devCommand("check-now", Image{}, selfupdate.Layout{Root: t.TempDir()}, &out); code != 1 || !strings.Contains(out.String(), "not a DEV image") {
		t.Fatalf("%d %q", code, out.String())
	}
}

func TestSignalShimRejectsNonShimPid(t *testing.T) {
	l := selfupdate.Layout{Root: t.TempDir()}
	if err := signalShim(l); err == nil {
		t.Error("missing pid file accepted")
	}
	os.WriteFile(pidFile(l), []byte("1\n"), 0o644)
	if err := signalShim(l); err == nil {
		t.Error("pid 1 accepted")
	}
	os.WriteFile(pidFile(l), []byte("0\n"), 0o644)
	if err := signalShim(l); err == nil {
		t.Error("pid 0 accepted")
	}
	// the two-column file ("pid starttime") must reach the cmdline check, not fail as "not a pid"
	sl := exec.Command("sleep", "30") // a live pid whose cmdline is not a shim (never signal this test binary)
	if err := sl.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { sl.Process.Kill(); sl.Wait() }()
	// between fork and exec the child still carries this test binary's cmdline (it contains "boot"); wait for the exec
	for i := 0; i < 5000; i++ {
		if b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", sl.Process.Pid)); strings.Contains(string(b), "sleep") {
			break
		}
		time.Sleep(time.Millisecond)
	}
	os.WriteFile(pidFile(l), []byte(strconv.Itoa(sl.Process.Pid)+" 19190170\n"), 0o644)
	if err := signalShim(l); err == nil || strings.Contains(err.Error(), "not a pid") {
		t.Errorf("two-column pid file: %v", err)
	}
}

// check-now end to end against a static directory shaped like the dev server: signed manifest, one bin tarball.
func TestCheckNowAgainstDevDir(t *testing.T) {
	pub, priv, _ := selfupdate.GenerateKey(rand.Reader)
	files := map[string][]byte{}
	var tb bytes.Buffer
	gz := gzip.NewWriter(&tb)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "d2bot", Mode: 0o755, Size: 3, Typeflag: tar.TypeReg})
	tw.Write([]byte("bot"))
	tw.Close()
	gz.Close()
	files["bin.tar.gz"] = tb.Bytes()
	sum := sha256.Sum256(tb.Bytes())
	m := selfupdate.Manifest{Schema: 1, Version: "0.0.2611081530", Seq: 2611081530, Issued: "2026-11-08T15:30:00Z", Channel: "dev", MinImage: 1,
		Compat: selfupdate.Compat{BotAPI: 1, D2DCtl: 1, DataSchema: 1},
		Files:  []selfupdate.File{{Name: "bin.tar.gz", SHA256: hex.EncodeToString(sum[:]), Size: int64(tb.Len()), Dest: "bin"}}}
	raw, _ := m.Marshal()
	files["MANIFEST.json"], files["MANIFEST.json.sig"] = raw, selfupdate.Sign(priv, raw)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/dl/") {
			w.Write(files[strings.TrimPrefix(r.URL.Path, "/dl/")])
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/releases") {
			http.NotFound(w, r)
			return
		}
		var as []map[string]any
		for n := range files {
			as = append(as, map[string]any{"name": n, "browser_download_url": srv.URL + "/dl/" + n})
		}
		json.NewEncoder(w).Encode([]any{map[string]any{"tag_name": "app-v" + m.Version, "assets": as}})
	}))
	defer srv.Close()

	root := t.TempDir()
	t.Setenv("DIDLE_DEV", "1")
	t.Setenv("D2BOT_UPDATE_URL", srv.URL)
	t.Setenv("D2BOT_UPDATE_PUBKEY", string(selfupdate.EncodePublicKey(pub)))
	t.Setenv("D2BOT_UPDATE_CHECK", "manual")
	layout := selfupdate.Layout{Root: root}
	img := Image{ABI: 1, BaseVersion: "0.0.0", Local: selfupdate.BuildCompat}
	// the "shim" is this test process; it must survive the SIGHUP
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	defer signal.Stop(hup)
	os.WriteFile(pidFile(layout), []byte(strconv.Itoa(os.Getpid())), 0o644)

	var out bytes.Buffer
	if code := devCommand("check-now", img, layout, &out); code != 3 {
		t.Fatalf("untrusted key: code %d %q", code, out.String()) // the image does not trust the dev key (img.Keys empty)
	}
	if !strings.HasPrefix(out.String(), "REJECTED") {
		t.Fatalf("want REJECTED, got %q", out.String())
	}
	img.Keys = []ed25519.PublicKey{pub}
	out.Reset()
	if code := devCommand("check-now", img, layout, &out); code != 0 || strings.TrimSpace(out.String()) != "UPDATE 0.0.0 0.0.2611081530" {
		t.Fatalf("code %d %q", code, out.String())
	}
	select {
	case <-hup:
	case <-time.After(2 * time.Second):
		t.Fatal("the shim was not signalled")
	}
	if layout.CurrentVersion() != "0.0.2611081530" {
		t.Fatalf("current %q", layout.CurrentVersion())
	}
	out.Reset()
	img.BaseVersion = "0.0.0"
	if code := devCommand("check-now", img, layout, &out); code != 0 || !strings.HasPrefix(out.String(), "CURRENT") {
		t.Fatalf("second check: %d %q", code, out.String())
	}
	out.Reset()
	if code := devCommand("rollback-now", img, layout, &out); code != 0 || !strings.HasPrefix(out.String(), "ROLLBACK") {
		t.Fatalf("rollback: %d %q", code, out.String())
	}
	<-hup
	if layout.CurrentVersion() != "" {
		t.Fatalf("rollback to base left current %q", layout.CurrentVersion())
	}
}

// Drill finding: a second shim must not take over boot.pid of a running one; canary finding: a pid file that
// survived `docker restart` names a pid that is live again (reused) and must not block the start.
func TestOtherShimRunning(t *testing.T) {
	mk := func(cmd string, ticks uint64, at time.Time, ppids map[int]int) procView {
		return procView{
			cmdline: func(pid int) ([]byte, error) {
				if cmd == "" {
					return nil, os.ErrNotExist
				}
				return []byte(cmd), nil
			},
			start: func(pid int) (uint64, time.Time, error) {
				if cmd == "" {
					return 0, time.Time{}, os.ErrNotExist
				}
				return ticks, at, nil
			},
			ppid: func(pid int) (int, error) {
				if pp, ok := ppids[pid]; ok {
					return pp, nil
				}
				return 0, os.ErrNotExist
			},
		}
	}
	boot := "/opt/didle/boot\x00"
	old := time.Now().Add(-time.Hour)
	l := selfupdate.Layout{Root: t.TempDir()}
	if _, ok := otherShimRunning(l, 50, mk(boot, 7, old, nil)); ok {
		t.Error("no pid file: reported a shim")
	}
	write := func(s string) { os.WriteFile(pidFile(l), []byte(s), 0o644) }
	write("4242 777\n")
	if pid, ok := otherShimRunning(l, 50, mk(boot, 777, old, nil)); !ok || pid != 4242 {
		t.Errorf("real live second shim not seen: %d %v", pid, ok)
	}
	if _, ok := otherShimRunning(l, 50, mk(boot, 999, old, nil)); ok {
		t.Error("stale pid reused by a process with another start time blocked the start")
	}
	if _, ok := otherShimRunning(l, 4242, mk(boot, 777, old, nil)); ok {
		t.Error("our own pid counted as another shim")
	}
	if _, ok := otherShimRunning(l, 50, mk(boot, 777, old, map[int]int{50: 20, 20: 4242})); ok {
		t.Error("an ancestor counted as another shim")
	}
	if _, ok := otherShimRunning(l, 50, mk("", 0, old, nil)); ok {
		t.Error("stale pid (process gone) blocked the start")
	}
	if _, ok := otherShimRunning(l, 50, mk("sleep\x0060\x00", 777, old, nil)); ok {
		t.Error("pid reused by another program blocked the start")
	}
	write("4242\n") // legacy file: pid only
	if _, ok := otherShimRunning(l, 50, mk(boot, 1, old, nil)); !ok {
		t.Error("legacy file, process older than the file: a real shim was missed")
	}
	if _, ok := otherShimRunning(l, 50, mk(boot, 1, time.Now().Add(time.Hour), nil)); ok {
		t.Error("legacy file, process newer than the file: reused pid blocked the start")
	}
	write("garbage\n")
	if _, ok := otherShimRunning(l, 50, mk(boot, 1, old, nil)); ok {
		t.Error("garbage file blocked the start")
	}
}

func TestWriteShimPidRoundTrip(t *testing.T) {
	l := selfupdate.Layout{Root: t.TempDir()}
	p := realProc()
	writeShimPid(l, os.Getpid(), p)
	raw, _ := os.ReadFile(pidFile(l))
	if f := strings.Fields(string(raw)); len(f) != 2 {
		t.Fatalf("pid file %q has no start time", raw)
	}
	// seen from a different "self", our own live process must be recognised as the recorded shim when it is named boot
	p.cmdline = func(int) ([]byte, error) { return []byte("boot\x00"), nil }
	if pid, ok := otherShimRunning(l, 1<<30, p); !ok || pid != os.Getpid() {
		t.Errorf("round trip failed: %d %v", pid, ok)
	}
}
