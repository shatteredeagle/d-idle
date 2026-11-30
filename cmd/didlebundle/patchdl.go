package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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
// DefaultPatchSource is EMPTY on purpose: the vendor address and the hash of the file it serves have to be taken from
// the vendor's server by the owner (U: neither is known to this repo), and until they are, a download is refused
// with a sentence. The function itself is proven only against a fake local server (patchdl_test.go).

// PatchSource says where the file is and what it must hash to.
type PatchSource struct {
	URL    string // https, the vendor's server
	SHA256 string // lowercase hex of the file served
	Name   string // file name to keep it under in the data folder, a base name
}

// DefaultPatchSource is deliberately unset (U, see above).
var DefaultPatchSource = PatchSource{}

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
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname())) { // plain http only to this computer (tests)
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
// client with the redirect rule below). The file is written under a temporary name and renamed only after the hash
// matched; on any failure nothing stays behind.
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: the server answered %s", resp.Status)
	}
	if resp.ContentLength > MaxPatchBytes {
		return "", fmt.Errorf("download refused: the file is %d MB, more than the %d MB limit", resp.ContentLength>>20, MaxPatchBytes>>20)
	}
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(destDir, ".patch-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // a no-op after the rename
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, MaxPatchBytes+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	if n > MaxPatchBytes {
		return "", fmt.Errorf("download refused: more than %d MB", MaxPatchBytes>>20)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != src.SHA256 {
		return "", fmt.Errorf("the downloaded file does not match the expected fingerprint (got %s); it was discarded", got)
	}
	final := filepath.Join(destDir, src.Name)
	if err := os.Rename(tmp.Name(), final); err != nil {
		return "", err
	}
	return final, nil
}

// Confirm reads one line and says whether it is exactly ConfirmWord (case and surrounding space ignored). Anything
// else, including end of input, is a no.
func Confirm(line string, err error) bool {
	return err == nil && strings.EqualFold(strings.TrimSpace(line), ConfirmWord)
}
