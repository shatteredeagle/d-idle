package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/launch"
)

// The values of docs/research/patch-source-2026-11-30.md (V, fetched that day). If internal/launch changes them this
// fails until the research doc and this test are updated together.
func TestDefaultPatchSourcePinned(t *testing.T) {
	d := DefaultPatchSource
	if d.URL != "http://ftp.blizzard.com/pub/diablo2exp/patches/PC/LODPatch_114d.exe" ||
		d.SHA256 != "5ee5b6f09c338324db14ea3ec03a4b8a9b36e4eea249bb12f1fb592558d6434d" || d.Size != 6343200 ||
		d.Name != PatchFileName {
		t.Errorf("default patch source drifted: %+v", d)
	}
	if d.URL != launch.PatchURL || d.SHA256 != launch.PatchSHA256 || d.Size != launch.PatchSize {
		t.Error("default patch source is not the internal/launch pin")
	}
	if err := d.validate(); err != nil {
		t.Errorf("the pinned source is refused: %v", err)
	}
	// plain http is allowed for that one address only
	o := d
	o.URL = "http://ftp.blizzard.com/other.exe"
	if err := o.validate(); err == nil {
		t.Error("plain http to another path of the vendor host was accepted")
	}
}

// noNet makes any request to a non-loopback host fail, so no test can reach the real server.
type noNet struct{}

func (noNet) RoundTrip(r *http.Request) (*http.Response, error) {
	if !isLoopbackHost(r.URL.Hostname()) {
		return nil, errors.New("test tried to leave the machine: " + r.URL.Host)
	}
	return http.DefaultTransport.RoundTrip(r)
}

var fakeClient = &http.Client{Transport: noNet{}}

func pinned(url string, body []byte) PatchSource {
	return PatchSource{URL: url + "/p.exe", SHA256: sum(body), Name: PatchFileName, Size: int64(len(body))}
}

func entries(dir string) []string {
	var n []string
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		n = append(n, e.Name())
	}
	return n
}

func TestDownloadPatchPinnedSize(t *testing.T) {
	body := []byte("0123456789abcdef")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer srv.Close()
	dest := t.TempDir()
	p, err := DownloadPatch(context.Background(), fakeClient, pinned(srv.URL, body), dest)
	if err != nil {
		t.Fatal(err)
	}
	if p != filepath.Join(dest, PatchFileName) {
		t.Errorf("kept at %s", p)
	}
	if got, _ := os.ReadFile(p); string(got) != string(body) {
		t.Error("content differs")
	}
	if n := entries(dest); len(n) != 1 {
		t.Errorf("leftovers: %v", n)
	}
}

func TestDownloadPatchMismatchAndSize(t *testing.T) {
	body := []byte("0123456789abcdef")
	for name, served := range map[string][]byte{
		"same size, other bytes": []byte("fedcba9876543210"),
		"shorter":                body[:8],
		"longer":                 append(append([]byte{}, body...), "xx"...),
	} {
		served := served
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(served) }))
		dest := t.TempDir()
		_, err := DownloadPatch(context.Background(), fakeClient, pinned(srv.URL, body), dest)
		srv.Close()
		if err == nil || (!strings.Contains(err.Error(), "fingerprint") && !strings.Contains(err.Error(), "limit")) {
			t.Errorf("%s: %v", name, err)
		}
		if n := entries(dest); len(n) != 0 {
			t.Errorf("%s: left %v", name, n)
		}
	}
}

func TestDownloadPatchResume(t *testing.T) {
	body := []byte("0123456789abcdefghij")
	var gotRange string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRange = r.Header.Get("Range")
		http.ServeContent(w, r, "p.exe", time.Time{}, strings.NewReader(string(body)))
	}))
	defer srv.Close()
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, PatchFileName+".part"), body[:7], 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := DownloadPatch(context.Background(), fakeClient, pinned(srv.URL, body), dest)
	if err != nil {
		t.Fatal(err)
	}
	if gotRange != "bytes=7-" {
		t.Errorf("Range header %q", gotRange)
	}
	if got, _ := os.ReadFile(p); string(got) != string(body) {
		t.Errorf("resumed file %q", got)
	}
	if n := entries(dest); len(n) != 1 {
		t.Errorf("leftovers: %v", n)
	}
}

func TestDownloadPatchRedirectOtherHost(t *testing.T) {
	body := []byte("good")
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/p.exe", http.StatusFound)
	}))
	defer srv.Close()
	dest := t.TempDir()
	_, err := DownloadPatch(context.Background(), fakeClient, pinned(srv.URL, body), dest)
	if err == nil || !strings.Contains(err.Error(), "only") {
		t.Errorf("redirect to another host: %v", err)
	}
	if n := entries(dest); len(n) != 0 {
		t.Errorf("left %v", n)
	}
}

func TestPlanHandsPatchToD2d(t *testing.T) {
	c := 2
	in := testInput(false, &c)
	p, err := BuildPlan(in)
	if err != nil || strings.Contains(p.Masked(), PatchEnv) {
		t.Fatalf("no patch: %v %s", err, p.Masked())
	}
	in.Patch = "/data/patch/" + PatchFileName
	p, err = BuildPlan(in)
	if err != nil || !strings.Contains(p.Masked(), PatchEnv+"=/data/patch/"+PatchFileName) {
		t.Fatalf("patch: %v %s", err, p.Masked())
	}
}

func TestManualPatchMessage(t *testing.T) {
	m := ManualPatchMessage(DefaultPatchSource, "/d")
	for _, w := range []string{launch.PatchURL, launch.PatchSHA256, strconv.Itoa(launch.PatchSize), filepath.Join("/d", "patch", PatchFileName)} {
		if !strings.Contains(m, w) {
			t.Errorf("message lacks %q", w)
		}
	}
}
