package didleupdate

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"d2lod-bot/internal/selfupdate"
)

type fakeRel struct {
	tag        string
	draft, pre bool
	m          Manifest
	archive    []byte // served for the linux asset
	badSig     bool
}

type fake struct {
	t        *testing.T
	srv      *httptest.Server
	priv     ed25519.PrivateKey
	rels     []fakeRel
	status   int // non-zero: list endpoint answers this
	hdr      map[string]string
	etag     string
	hits     atomic.Int32 // asset requests
	archive  func(w http.ResponseWriter, r *http.Request, data []byte)
	redirect string // when set, archive asset redirects here
}

func newFake(t *testing.T) (*fake, *Client) {
	t.Helper()
	pub, priv := newKey(t)
	t.Cleanup(ReplaceKeys(pub))
	f := &fake{t: t, priv: priv, etag: `"e1"`}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	c := &Client{BaseURL: f.srv.URL, AllowInsecure: true, AllowHost: func(h string) bool { return h == "127.0.0.1" }}
	return f, c
}

func (f *fake) rel(tag, version, channel string, archive []byte) *fakeRel {
	sum := sha256.Sum256(archive)
	m := sample()
	m.Version, m.Channel = version, channel
	m.Assets = []Asset{{OS: "linux", Arch: "x86_64", Name: "didle-" + version + "-linux-x86_64.tar.gz",
		SHA256: hex.EncodeToString(sum[:]), Size: int64(len(archive)), UnpackedSize: 99}}
	m.Revoke = Revoke{}
	f.rels = append(f.rels, fakeRel{tag: tag, m: m, archive: archive})
	return &f.rels[len(f.rels)-1]
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case strings.HasSuffix(p, "/releases"):
		if f.status != 0 {
			for k, v := range f.hdr {
				w.Header().Set(k, v)
			}
			w.WriteHeader(f.status)
			return
		}
		if r.Header.Get("If-None-Match") == f.etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", f.etag)
		var out []map[string]any
		for _, x := range f.rels {
			var as []map[string]string
			for _, n := range []string{ManifestName, SigName, x.m.Assets[0].Name} {
				as = append(as, map[string]string{"name": n, "browser_download_url": f.srv.URL + "/dl/" + x.tag + "/" + n})
			}
			out = append(out, map[string]any{"tag_name": x.tag, "draft": x.draft, "prerelease": x.pre, "assets": as})
		}
		json.NewEncoder(w).Encode(out)
	case strings.HasPrefix(p, "/dl/"):
		f.hits.Add(1)
		parts := strings.SplitN(strings.TrimPrefix(p, "/dl/"), "/", 2)
		for _, x := range f.rels {
			if x.tag != parts[0] {
				continue
			}
			raw, _ := x.m.Marshal()
			switch parts[1] {
			case ManifestName:
				w.Write(raw)
			case SigName:
				s := selfupdate.Sign(f.priv, raw)
				if x.badSig {
					s = selfupdate.Sign(f.priv, append(raw, ' '))
				}
				w.Write(s)
			default:
				if f.redirect != "" {
					http.Redirect(w, r, f.redirect, http.StatusFound)
					return
				}
				if f.archive != nil {
					f.archive(w, r, x.archive)
					return
				}
				w.Write(x.archive)
			}
			return
		}
		http.NotFound(w, r)
	}
}

func TestCheckPicksNewestAndVerifies(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	f.rel("didle-v0.2.0", "0.2.0", ChannelStable, []byte("bb"))
	f.rel("app-v9.0.0", "9.0.0", ChannelStable, []byte("c"))
	r, etag, err := c.Check(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "didle-v0.2.0" || r.Manifest.Version != "0.2.0" || etag != `"e1"` {
		t.Fatalf("got %s %s %s", r.Tag, r.Manifest.Version, etag)
	}
}

func TestChannelHidesRC(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	f.rel("didle-v0.2.0-rc1", "0.2.0", ChannelRC, []byte("b")).pre = true
	f.rel("didle-v0.2.0-rc2", "0.2.0", ChannelRC, []byte("c")).pre = true
	f.rel("didle-v0.3.0", "0.3.0", ChannelStable, []byte("d")).draft = true

	r, _, err := c.Check(context.Background(), "", "")
	if err != nil || r.Tag != "didle-v0.1.0" {
		t.Fatalf("stable: %v %s", err, r.Tag)
	}
	r, _, err = c.Check(context.Background(), "", ChannelRC)
	if err != nil || r.Tag != "didle-v0.2.0-rc2" || r.Manifest.Channel != ChannelRC {
		t.Fatalf("rc: %v %s", err, r.Tag)
	}
	// the stable release of the same version beats its candidates
	f.rel("didle-v0.2.0", "0.2.0", ChannelStable, []byte("e"))
	r, _, _ = c.Check(context.Background(), "", ChannelRC)
	if r.Tag != "didle-v0.2.0" {
		t.Fatalf("stable should beat rc, got %s", r.Tag)
	}
}

func TestOnlyRCReleasesAndStableChannel(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0-rc1", "0.1.0", ChannelRC, []byte("a")).pre = true
	if _, _, err := c.Check(context.Background(), "", ""); !errors.Is(err, ErrNoRelease) {
		t.Fatalf("want ErrNoRelease, got %v", err)
	}
}

func TestBadTagsIgnored(t *testing.T) {
	f, c := newFake(t)
	for _, tag := range []string{"didle-v1.2", "didle-vx", "didle-v0.5.0-beta", "didle-v0.5.0-rc0", "didle-v0.5.0-rc01"} {
		f.rel(tag, "0.5.0", ChannelStable, []byte("a"))
	}
	if _, _, err := c.Check(context.Background(), "", ChannelRC); !errors.Is(err, ErrNoRelease) {
		t.Fatalf("want ErrNoRelease, got %v", err)
	}
}

func TestETag304(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	r, etag, err := c.Check(context.Background(), `"e1"`, "")
	if err != nil || !r.NotModified || etag != `"e1"` || f.hits.Load() != 0 {
		t.Fatalf("%+v %q %v hits=%d", r, etag, err, f.hits.Load())
	}
}

func TestBadSignatureKeepsETagAndFetchesNoArchive(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a")).badSig = true
	_, etag, err := c.Check(context.Background(), `"old"`, "")
	if err == nil || !strings.Contains(err.Error(), "not signed by the d.idle release key") {
		t.Fatalf("got %v", err)
	}
	if etag != `"old"` {
		t.Fatalf("etag moved to %q", etag)
	}
	if f.hits.Load() != 2 { // manifest and sig only
		t.Fatalf("asset requests %d", f.hits.Load())
	}
}

func TestSignedByWrongKeyRefused(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	other, _ := newKey(t)
	defer ReplaceKeys(other)()
	if _, _, err := c.Check(context.Background(), "", ""); err == nil {
		t.Fatal("accepted a manifest signed by an untrusted key")
	}
}

func TestNoKeysEmbeddedRefuses(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	defer ReplaceKeys()()
	if _, _, err := c.Check(context.Background(), "", ""); !errors.Is(err, ErrNoKeys) {
		t.Fatalf("got %v", err)
	}
}

func TestTagManifestMismatch(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.3.0", "0.2.0", ChannelStable, []byte("a")) // old signed manifest on a newer tag
	if _, _, err := c.Check(context.Background(), "", ""); err == nil || !strings.Contains(err.Error(), "does not match release tag") {
		t.Fatalf("got %v", err)
	}
	f.rels = nil
	f.rel("didle-v0.3.0-rc1", "0.3.0", ChannelStable, []byte("a")) // rc tag, stable manifest
	if _, _, err := c.Check(context.Background(), "", ChannelRC); err == nil || !strings.Contains(err.Error(), "channel") {
		t.Fatalf("got %v", err)
	}
}

// The workflow only makes plain didle-vX.Y.Z tags; an rc manifest on one (the
// real 0.1.3 release) must be found by an rc client and stay hidden from stable.
func TestPlainTagCarriesRCManifest(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.3", "0.1.3", ChannelRC, []byte("a")).pre = true
	r, _, err := c.Check(context.Background(), "", ChannelRC)
	if err != nil || r.Manifest.Channel != ChannelRC || r.Tag != "didle-v0.1.3" {
		t.Fatalf("rc client: %v %+v", err, r.Tag)
	}
	if _, _, err := c.Check(context.Background(), "", ""); !errors.Is(err, ErrNoRelease) {
		t.Fatalf("stable client: %v", err)
	}
	f.rels[0].pre = false // a mislabeled release still stops at Admit
	r, _, err = c.Check(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Manifest.Admit(Install{Version: "0.1.0", DataSchema: 1}, Floor{}); !errors.Is(err, ErrChannel) {
		t.Fatalf("admit: %v", err)
	}
}

func TestStatusMessages(t *testing.T) {
	cases := []struct {
		status int
		hdr    map[string]string
		is     error
		text   string
	}{
		{403, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": "1800000000"}, ErrRateLimited, "resets at"},
		{429, map[string]string{"Retry-After": "60"}, ErrRateLimited, "retry after 60s"},
		{429, nil, ErrRateLimited, ""},
		{403, nil, nil, "HTTP 403"},
		{404, nil, nil, "HTTP 404"},
		{503, nil, nil, "try again later"},
	}
	for _, tc := range cases {
		f, c := newFake(t)
		f.status, f.hdr = tc.status, tc.hdr
		_, etag, err := c.Check(context.Background(), `"x"`, "")
		if err == nil || etag != `"x"` {
			t.Fatalf("%d: %v %q", tc.status, err, etag)
		}
		if tc.is != nil && !errors.Is(err, tc.is) {
			t.Fatalf("%d: want %v got %v", tc.status, tc.is, err)
		}
		if !strings.Contains(err.Error(), tc.text) {
			t.Fatalf("%d: %q lacks %q", tc.status, err, tc.text)
		}
	}
}

func TestOfflineMakesNoRequest(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	c.Offline = true
	if _, _, err := c.Check(context.Background(), "", ""); !errors.Is(err, ErrOffline) {
		t.Fatalf("got %v", err)
	}
}

func TestHostAndSchemeAllowList(t *testing.T) {
	f, c := newFake(t)
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	c.AllowHost = func(string) bool { return false }
	if _, _, err := c.Check(context.Background(), "", ""); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("host: %v", err)
	}
	c.AllowHost = func(h string) bool { return h == "127.0.0.1" }
	c.AllowInsecure = false
	if _, _, err := c.Check(context.Background(), "", ""); err == nil || !strings.Contains(err.Error(), "non-https") {
		t.Fatalf("scheme: %v", err)
	}
	if !DefaultAllow("objects.githubusercontent.com") || DefaultAllow("evilgithub.com") || DefaultAllow("githubusercontent.com.evil.io") {
		t.Fatal("default allow-list wrong")
	}
}

func checked(t *testing.T, f *fake, c *Client, archive []byte) Release {
	t.Helper()
	f.rel("didle-v0.1.0", "0.1.0", ChannelStable, archive)
	r, _, err := c.Check(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDownloadOK(t *testing.T) {
	f, c := newFake(t)
	data := []byte(strings.Repeat("payload", 1000))
	r := checked(t, f, c, data)
	dir := filepath.Join(t.TempDir(), "dl")
	var last int64
	p, err := c.Download(context.Background(), r, "linux", "x86_64", dir, func(n int64) { last = n })
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != string(data) || last != int64(len(data)) {
		t.Fatalf("content or progress wrong (%d)", last)
	}
	if _, err := os.Stat(p + ".part"); err == nil {
		t.Fatal(".part left behind")
	}
	if _, err := c.Download(context.Background(), r, "windows", "x86_64", dir, nil); err == nil {
		t.Fatal("no windows asset, expected an error")
	}
}

func partLeft(dir string) bool {
	m, _ := filepath.Glob(filepath.Join(dir, "*"))
	return len(m) != 0
}

func TestDownloadFailures(t *testing.T) {
	data := []byte(strings.Repeat("x", 5000))
	cases := []struct {
		name string
		srv  func(w http.ResponseWriter, r *http.Request, d []byte)
		is   error
	}{
		{"oversize body", func(w http.ResponseWriter, r *http.Request, d []byte) {
			w.Header().Set("Transfer-Encoding", "chunked")
			w.Write(d)
			w.(http.Flusher).Flush()
			w.Write([]byte("extra extra"))
		}, ErrSize},
		{"oversize announced", func(w http.ResponseWriter, r *http.Request, d []byte) {
			w.Header().Set("Content-Length", fmt.Sprint(len(d)+1))
			w.Write(d)
			w.Write([]byte("y"))
		}, ErrSize},
		{"truncated clean", func(w http.ResponseWriter, r *http.Request, d []byte) {
			w.Write(d[:100])
		}, ErrSize},
		{"truncated mid-stream", func(w http.ResponseWriter, r *http.Request, d []byte) {
			w.Header().Set("Content-Length", fmt.Sprint(len(d)))
			w.Write(d[:100])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}, nil},
		{"hash mismatch", func(w http.ResponseWriter, r *http.Request, d []byte) {
			b := append([]byte(nil), d...)
			b[0] ^= 1
			w.Write(b)
		}, ErrHash},
	}
	for _, tc := range cases {
		f, c := newFake(t)
		r := checked(t, f, c, data)
		f.archive = tc.srv
		dir := t.TempDir()
		_, err := c.Download(context.Background(), r, "linux", "x86_64", dir, nil)
		if err == nil || (tc.is != nil && !errors.Is(err, tc.is)) {
			t.Fatalf("%s: got %v", tc.name, err)
		}
		if partLeft(dir) {
			t.Fatalf("%s: files left in %s", tc.name, dir)
		}
	}
}

func TestDownloadHTTPError(t *testing.T) {
	f, c := newFake(t)
	r := checked(t, f, c, []byte("abc"))
	f.archive = func(w http.ResponseWriter, _ *http.Request, _ []byte) { w.WriteHeader(404) }
	if _, err := c.Download(context.Background(), r, "linux", "x86_64", t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("got %v", err)
	}
}

func TestRedirectToDisallowedHostRefused(t *testing.T) {
	f, c := newFake(t)
	r := checked(t, f, c, []byte("abc"))
	// same server, different host name: localhost is not on the allow-list
	f.redirect = strings.Replace(f.srv.URL, "127.0.0.1", "localhost", 1) + "/dl/x/y"
	dir := t.TempDir()
	_, err := c.Download(context.Background(), r, "linux", "x86_64", dir, nil)
	if err == nil || !strings.Contains(err.Error(), "redirect refused") {
		t.Fatalf("got %v", err)
	}
	if partLeft(dir) {
		t.Fatal("files left")
	}
}

func TestRedirectToAllowedHostFollowed(t *testing.T) {
	f, c := newFake(t)
	r := checked(t, f, c, []byte("abc"))
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("abc")) }))
	defer target.Close()
	f.redirect = target.URL + "/blob"
	if _, err := c.Download(context.Background(), r, "linux", "x86_64", t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestOversizeManifestRefused(t *testing.T) {
	f, c := newFake(t)
	r := f.rel("didle-v0.1.0", "0.1.0", ChannelStable, []byte("a"))
	r.m.Notes = strings.Repeat("n", MaxManifestBytes+10)
	if _, _, err := c.Check(context.Background(), "", ""); err == nil {
		t.Fatal("accepted an oversize manifest")
	}
}
