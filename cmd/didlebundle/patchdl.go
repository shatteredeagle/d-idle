package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"d2lod-bot/internal/launch"
)

// Opt-in download of the official 1.14d patch (decision D4, docs/research/standalone-app-2026-11-30.md). Rules:
//   - only ever started by the user typing the confirmation word in the wizard, and only when the launcher was started
//     with --offer-patch; nothing in a normal start calls this;
//   - only the vendor's own server, named in PatchSource; never Battle.net, never a mirror, never a redirect to
//     another host;
//   - the file is kept only if its SHA-256 equals the pinned one; it goes into the bundle's data folder, never into
//     the user's game folder;
//   - no game file is ever shipped by us.
//
// The vendor address, size and fingerprint are taken from internal/launch (the one place that pins them; a drift
// test in patchwire_test.go guards the copy in docs/research/patch-source-2026-11-30.md). V: the file was fetched and
// hashed on 2026-11-30. The server answers plain http only (https fails certificate verification), so the SHA-256 is
// the only integrity check and is mandatory.

// PatchSource says where the file is and what it must hash to.
type PatchSource struct {
	URL    string // the vendor's server; https, or the one pinned plain-http address
	SHA256 string // lowercase hex of the file served
	Name   string // file name to keep it under in the data folder, a base name
	Size   int64  // exact size in bytes, 0 = unknown (then only MaxPatchBytes bounds it)
}

// DefaultPatchSource is the official LoD 1.14d patch installer. The launcher passes it to d2d as it is (an MPQ
// appended to an installer stub, read directly by the engine); nothing is unpacked.
var DefaultPatchSource = PatchSource{URL: launch.PatchURL, SHA256: launch.PatchSHA256, Name: PatchFileName, Size: launch.PatchSize}

// MaxPatchBytes bounds the download: the installers of the 1.14 line are tens of MB.
const MaxPatchBytes = 256 << 20

var sha256RE = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ConfirmWord is what the user must type to start the download.
const ConfirmWord = "download"

func (s PatchSource) validate() error {
	if s.URL == "" || s.SHA256 == "" {
		return errors.New("this build has no vendor address and fingerprint for the patch yet, so nothing can be downloaded; copy Patch_D2.mpq from your own install instead")
	}
	if !sha256RE.MatchString(s.SHA256) {
		return fmt.Errorf("the pinned fingerprint %q is not a SHA-256", s.SHA256)
	}
	if n := filepath.Base(s.Name); s.Name == "" || n != s.Name || n == "." || n == ".." {
		return fmt.Errorf("the file name %q must be a plain name", s.Name)
	}
	u, err := url.Parse(s.URL)
	if err != nil || u.Host == "" {
		return fmt.Errorf("the patch address %q is not a web address", s.URL)
	}
	// plain http only to this computer (tests) or to the one pinned vendor address, which has no https
	if u.Scheme != "https" && !(u.Scheme == "http" && (isLoopbackHost(u.Hostname()) || s.URL == launch.PatchURL)) {
		return fmt.Errorf("the patch address must be https, got %q", u.Scheme)
	}
	return nil
}

func isLoopbackHost(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// DownloadPatch fetches src into destDir (created 0700) and returns the final path. client may be nil (a plain
// client with the redirect rule below). It reuses launch.Fetch: a .part file is resumed with a Range request, the
// hash is checked before the atomic rename, and a mismatch deletes the file (launch.ErrChecksum). A cut connection
// leaves the .part file for the next try; every other failure leaves nothing behind.
func DownloadPatch(ctx context.Context, client *http.Client, src PatchSource, destDir string) (string, error) {
	if err := src.validate(); err != nil {
		return "", err
	}
	start, _ := url.Parse(src.URL)
	c := http.Client{}
	if client != nil {
		c = *client
	}
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Host != start.Host || req.URL.Scheme != start.Scheme || len(via) > 3 {
			return fmt.Errorf("the server sent us to %s; only %s is allowed", req.URL.Host, start.Host)
		}
		return nil
	}
	c.Transport = &sizeGuard{next: c.Transport, max: maxFor(src)}
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return "", err
	}
	final := filepath.Join(destDir, src.Name)
	err := launch.Fetch(ctx, &c, launch.Download{URL: src.URL, Dest: final, SHA256: src.SHA256, Size: src.Size})
	switch {
	case errors.Is(err, launch.ErrChecksum):
		return "", errors.New("the downloaded file does not match the expected fingerprint; it was discarded")
	case err != nil:
		return "", fmt.Errorf("download failed: %w", err)
	}
	return final, nil
}

func maxFor(s PatchSource) int64 {
	if s.Size > 0 {
		return s.Size
	}
	return MaxPatchBytes
}

// sizeGuard refuses a full (200) answer that announces more than the pinned size before a byte is stored.
type sizeGuard struct {
	next http.RoundTripper
	max  int64
}

func (g *sizeGuard) RoundTrip(r *http.Request) (*http.Response, error) {
	next := g.next
	if next == nil {
		next = http.DefaultTransport
	}
	resp, err := next.RoundTrip(r)
	if err == nil && resp.StatusCode == http.StatusOK && resp.ContentLength > g.max {
		resp.Body.Close()
		return nil, fmt.Errorf("download refused: the file is %d bytes, more than the %d byte limit", resp.ContentLength, g.max)
	}
	return resp, err
}

// Confirm reads one line and says whether it is exactly ConfirmWord (case and surrounding space ignored). Anything
// else, including end of input, is a no.
func Confirm(line string, err error) bool {
	return err == nil && strings.EqualFold(strings.TrimSpace(line), ConfirmWord)
}
