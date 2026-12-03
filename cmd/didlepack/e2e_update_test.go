package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

// release is one fixture release built the way .github/workflows/didle-release.yml
// builds it: the real packer (Assemble, WriteTarGz, WriteZip) and the real
// cmd/didlemanifest, a plain didle-vX.Y.Z tag, the channel from release.json.
type release struct {
	version, channel string
	seq              int
}

func buildRelease(t *testing.T, manifestTool string, r release) (assetDir string) {
	t.Helper()
	in := fake(t)
	in.Version = r.version
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	assetDir = t.TempDir()
	lin := filepath.Join(assetDir, "didle-"+r.version+"-linux-x86_64.tar.gz")
	win := filepath.Join(assetDir, "didle-"+r.version+"-windows-x86_64.zip")
	if err := WriteTarGz(in.Out, "didle-"+r.version, lin); err != nil {
		t.Fatal(err)
	}
	if err := WriteZip(in.Out, "didle-"+r.version, win); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(manifestTool, "build", "-version", r.version, "-seq", fmt.Sprint(r.seq), "-channel", r.channel,
		"-min-from", "0.1.0", "-data-schema", "1", "-notes", "fixture", "-bot", "didle-v"+r.version, "-d2d", "didle-line-1",
		"-issued", "2026-12-01T00:00:00Z",
		"-asset", "linux/x86_64="+lin+",1000", "-asset", "windows/x86_64="+win+",1000",
		"-out", filepath.Join(assetDir, "MANIFEST.json")).CombinedOutput()
	if err != nil {
		t.Fatalf("didlemanifest build: %v\n%s", err, out)
	}
	return assetDir
}

// feed serves GitHub's release list and the assets of one release.
func feed(t *testing.T, tag string, prerelease bool, dir string, sig []byte) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/releases") {
			ents, _ := os.ReadDir(dir)
			var as []map[string]string
			for _, e := range ents {
				as = append(as, map[string]string{"name": e.Name(), "browser_download_url": srv.URL + "/dl/" + e.Name()})
			}
			as = append(as, map[string]string{"name": didleupdate.SigName, "browser_download_url": srv.URL + "/dl/" + didleupdate.SigName})
			json.NewEncoder(w).Encode([]map[string]any{{"tag_name": tag, "draft": false, "prerelease": prerelease, "assets": as}})
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/dl/")
		if name == didleupdate.SigName {
			w.Write(sig)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, filepath.Base(name)))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestUpdateClientAcceptsWorkflowOutput drives the real update client (Check,
// Admit, Download, Stage) against what the release workflow produces: a plain
// tag, an rc manifest, archives under didle-<version>/.
func TestUpdateClientAcceptsWorkflowOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("builds cmd/didlemanifest")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(t.TempDir(), "didlemanifest")
	cmd := exec.Command("go", "build", "-o", tool, "./cmd/didlemanifest")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("cannot build didlemanifest here: %v\n%s", err, out)
	}
	pub, priv, err := selfupdate.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(didleupdate.ReplaceKeys(pub))

	cases := []struct {
		name      string
		rel       release
		pre       bool
		install   didleupdate.Install
		floor     didleupdate.Floor
		wantAdmit error
	}{
		{"rc channel takes the published rc", release{"0.1.3", "rc", 4}, true,
			didleupdate.Install{Version: "0.1.0", DataSchema: 1, Channel: "rc"}, didleupdate.Floor{}, nil},
		{"rc1 to rc2 of one version", release{"0.1.3", "rc", 5}, true,
			didleupdate.Install{Version: "0.1.3", DataSchema: 1, Channel: "rc"}, didleupdate.Floor{Seq: 4, Version: "0.1.3"}, nil},
		{"rc to stable of one version", release{"0.1.3", "stable", 6}, false,
			didleupdate.Install{Version: "0.1.3", DataSchema: 1, Channel: "rc"}, didleupdate.Floor{Seq: 5, Version: "0.1.3"}, nil},
		{"the same release again is not newer", release{"0.1.3", "rc", 4}, true,
			didleupdate.Install{Version: "0.1.3", DataSchema: 1, Channel: "rc"}, didleupdate.Floor{Seq: 4, Version: "0.1.3"}, didleupdate.ErrNotNewer},
		{"an older seq of the same version is a downgrade", release{"0.1.3", "rc", 4}, true,
			didleupdate.Install{Version: "0.1.3", DataSchema: 1, Channel: "rc"}, didleupdate.Floor{Seq: 5, Version: "0.1.3"}, didleupdate.ErrDowngrade},
		{"stable install does not take an rc", release{"0.1.3", "rc", 4}, false,
			didleupdate.Install{Version: "0.1.0", DataSchema: 1}, didleupdate.Floor{}, didleupdate.ErrChannel},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := buildRelease(t, tool, tc.rel)
			raw, err := os.ReadFile(filepath.Join(dir, "MANIFEST.json"))
			if err != nil {
				t.Fatal(err)
			}
			srv := feed(t, "didle-v"+tc.rel.version, tc.pre, dir, selfupdate.Sign(priv, raw))
			c := &didleupdate.Client{BaseURL: srv.URL, AllowInsecure: true, AllowHost: func(h string) bool { return h == "127.0.0.1" }}
			rel, _, err := c.Check(context.Background(), "", tc.install.Channel)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if err := rel.Manifest.Admit(tc.install, tc.floor); !errors.Is(err, tc.wantAdmit) || (tc.wantAdmit == nil && err != nil) {
				t.Fatalf("Admit = %v, want %v", err, tc.wantAdmit)
			}
			if tc.wantAdmit != nil {
				return
			}
			for _, osName := range []string{"linux", "windows"} {
				ar, err := c.Download(context.Background(), rel, osName, "x86_64", t.TempDir(), nil)
				if err != nil {
					t.Fatalf("Download %s: %v", osName, err)
				}
				a, err := rel.Manifest.PickAsset(osName, "x86_64")
				if err != nil {
					t.Fatal(err)
				}
				bundle := t.TempDir()
				if err := didleupdate.Stage(bundle, rel.Manifest, strings.Repeat("ab", 32), ar, a, didleupdate.StageOptions{}); err != nil {
					t.Fatalf("Stage %s: %v", osName, err)
				}
				if r, err := didleupdate.ReadReady(bundle); err != nil || r.Version != tc.rel.version {
					t.Fatalf("ready %s: %+v, %v", osName, r, err)
				}
				if _, err := os.Stat(filepath.Join(bundle, ".upd", "new", "VERSION")); err != nil {
					t.Fatalf("staged tree lacks VERSION: %v", err)
				}
			}
		})
	}
}
