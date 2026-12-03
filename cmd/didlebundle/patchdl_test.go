package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func srcFor(url string, body []byte) PatchSource {
	return PatchSource{URL: url + "/patch.exe", SHA256: sum(body), Name: "LODPatch.exe"}
}

func TestDownloadPatch(t *testing.T) {
	body := []byte("pretend patch bytes")
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write(body)
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "patch")
	p, err := DownloadPatch(context.Background(), nil, srcFor(srv.URL, body), dest)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(p); string(got) != string(body) || filepath.Dir(p) != dest {
		t.Fatalf("kept %q at %s", got, p)
	}
	if hits != 1 {
		t.Errorf("%d requests", hits)
	}
	ents, _ := os.ReadDir(dest)
	if len(ents) != 1 {
		t.Errorf("leftover files: %v", ents)
	}
}

func TestDownloadPatchRefusals(t *testing.T) {
	body := []byte("good")
	var handler http.HandlerFunc = func(w http.ResponseWriter, r *http.Request) { w.Write(body) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler(w, r) }))
	defer srv.Close()
	good := srcFor(srv.URL, body)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer other.Close()

	cases := []struct {
		name string
		src  PatchSource
		h    http.HandlerFunc
		want string
	}{
		{"unset source", PatchSource{}, nil, "no vendor address"},
		{"wrong hash", PatchSource{URL: good.URL, SHA256: sum([]byte("else")), Name: "x.exe"}, nil, "does not match"},
		{"bad hash text", PatchSource{URL: good.URL, SHA256: "ABC", Name: "x.exe"}, nil, "not a SHA-256"},
		{"path in name", PatchSource{URL: good.URL, SHA256: good.SHA256, Name: "../x.exe"}, nil, "plain name"},
		{"plain http to a stranger", PatchSource{URL: "http://example.invalid/p", SHA256: good.SHA256, Name: "x"}, nil, "https"},
		{"404", good, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, "404"},
		{"redirect to another host", good, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+"/p", http.StatusFound)
		}, "only"},
		{"too large", good, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "999999999999")
			w.WriteHeader(200)
		}, "limit"},
	}
	for _, c := range cases {
		handler = c.h
		if handler == nil {
			handler = func(w http.ResponseWriter, r *http.Request) { w.Write(body) }
		}
		dest := filepath.Join(t.TempDir(), "p")
		_, err := DownloadPatch(context.Background(), nil, c.src, dest)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
		if ents, _ := os.ReadDir(dest); len(ents) != 0 {
			t.Errorf("%s: left %v behind", c.name, ents)
		}
	}
}

func TestDownloadPatchCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "x") }))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := DownloadPatch(ctx, nil, srcFor(srv.URL, []byte("x")), t.TempDir()); err == nil {
		t.Error("a cancelled context still downloaded")
	}
}

func TestConfirm(t *testing.T) {
	if !Confirm("  Download \n", nil) || Confirm("yes\n", nil) || Confirm("download", io.EOF) || Confirm("", nil) {
		t.Error("only the word counts")
	}
}

// Nothing outside the wizard may start a download: the only caller of DownloadPatch in non-test code is the wizard.
func TestNoAutomaticDownload(t *testing.T) {
	ents, _ := os.ReadDir(".")
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || n == "patchdl.go" || n == "wizard.go" || n == "webwizard.go" {
			continue
		}
		b, _ := os.ReadFile(n)
		// webwizard.go only SERVES the setup page on loopback (no client, no outbound request).
		// monitor.go talks to the launcher's own dashboard (the address it started), nothing else.
		if strings.Contains(string(b), "DownloadPatch") || n != "monitor.go" && strings.Contains(string(b), "net/http\"") {
			t.Errorf("%s reaches the network code", n)
		}
	}
}
