package didleupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/selfupdate"
)

// DefaultRepo is the public bot repository that hosts the releases.
const DefaultRepo = selfupdate.DefaultRepo

// TagPrefix starts every release tag of this line.
const TagPrefix = "didle-v"

const (
	maxListBytes = 4 << 20
	maxSigBytes  = 4096
)

// Errors a caller can match with errors.Is.
var (
	ErrOffline     = errors.New("updates are switched off")
	ErrRateLimited = errors.New("GitHub rate limit reached; try again later")
	ErrNoRelease   = errors.New("no matching release found")
	ErrSize        = errors.New("download size does not match the signed manifest")
	ErrHash        = errors.New("download hash does not match the signed manifest")
)

// Client talks to the GitHub Releases API. Nothing here runs by itself: every
// network call is a method a person's click (or --update) invokes. Outbound
// requests, redirects included, go only to hosts AllowHost accepts and only
// over https unless AllowInsecure is set (tests against httptest).
type Client struct {
	Repo          string
	BaseURL       string // default https://api.github.com
	HTTP          *http.Client
	UserAgent     string // didle-updater/<version>
	Offline       bool   // DIDLE_UPDATE=off
	AllowHost     func(host string) bool
	AllowInsecure bool
}

// Release is a located, signature-verified release. Manifest is trustworthy;
// Tag and the asset URLs are only as trustworthy as the host allow-list.
type Release struct {
	Tag         string
	Manifest    Manifest
	NotModified bool // 304: nothing newer than the ETag the caller holds
	assets      map[string]string
}

type ghRelease struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// DefaultAllow is the production host allow-list (design 4).
func DefaultAllow(host string) bool {
	return host == "api.github.com" || host == "github.com" || strings.HasSuffix(host, ".githubusercontent.com")
}

func (c *Client) allow() func(string) bool {
	if c.AllowHost != nil {
		return c.AllowHost
	}
	return DefaultAllow
}

func (c *Client) permitted(u *url.URL) error {
	if u.Scheme != "https" && !(c.AllowInsecure && u.Scheme == "http") {
		return fmt.Errorf("refusing non-https URL scheme %q", u.Scheme)
	}
	if !c.allow()(u.Hostname()) {
		return fmt.Errorf("host %s is not allowed", u.Hostname())
	}
	return nil
}

func (c *Client) httpc() *http.Client {
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Minute}
	}
	cp := *hc
	cp.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 {
			return errors.New("too many redirects")
		}
		if err := c.permitted(req.URL); err != nil {
			return fmt.Errorf("redirect refused: %w", err)
		}
		return nil
	}
	return &cp
}

// get issues one GET. The caller closes the body. Rate limiting and server
// trouble become messages here so every call reports them the same way.
func (c *Client) get(ctx context.Context, raw string, hdr map[string]string) (*http.Response, error) {
	if c.Offline {
		return nil, ErrOffline
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if err := c.permitted(u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	ua := c.UserAgent
	if ua == "" {
		ua = "didle-updater/unknown"
	}
	req.Header.Set("User-Agent", ua)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.httpc().Do(req)
	if err != nil {
		return nil, err
	}
	if limited(resp) {
		resp.Body.Close()
		return nil, rateLimitErr(resp)
	}
	if resp.StatusCode >= 500 {
		resp.Body.Close()
		return nil, fmt.Errorf("server error (HTTP %d); try again later", resp.StatusCode)
	}
	return resp, nil
}

func limited(r *http.Response) bool {
	return r.StatusCode == http.StatusTooManyRequests ||
		(r.StatusCode == http.StatusForbidden && r.Header.Get("X-RateLimit-Remaining") == "0")
}

func rateLimitErr(r *http.Response) error {
	if s := r.Header.Get("X-RateLimit-Reset"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return fmt.Errorf("%w (resets at %s)", ErrRateLimited, time.Unix(n, 0).UTC().Format("15:04 MST"))
		}
	}
	if s := r.Header.Get("Retry-After"); s != "" {
		return fmt.Errorf("%w (retry after %ss)", ErrRateLimited, s)
	}
	return ErrRateLimited
}

func readCapped(r io.Reader, n int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, n+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > n {
		return nil, errors.New("response too large")
	}
	return b, nil
}

// tagInfo splits didle-v<x.y.z>[-rcN]. A release candidate tag cannot be a
// manifest version (that is strict x.y.z), so its manifest carries the base
// version with channel rc.
func tagInfo(tag string) (base string, rc int, isRC bool, ok bool) {
	rest, found := strings.CutPrefix(tag, TagPrefix)
	if !found {
		return "", 0, false, false
	}
	base, suffix, hasSuffix := strings.Cut(rest, "-")
	if _, err := selfupdate.ParseVersion(base); err != nil {
		return "", 0, false, false
	}
	if !hasSuffix {
		return base, 0, false, true
	}
	n, found := strings.CutPrefix(suffix, "rc")
	v, err := strconv.Atoi(n)
	if !found || err != nil || v < 1 || strconv.Itoa(v) != n {
		return "", 0, false, false
	}
	return base, v, true, true
}

// newer orders tags: higher base wins; the stable tag beats its own rcs.
func newer(aBase string, aRC int, aIsRC bool, bBase string, bRC int, bIsRC bool) bool {
	if c := selfupdate.CompareVersions(aBase, bBase); c != 0 {
		return c > 0
	}
	if aIsRC != bIsRC {
		return !aIsRC
	}
	return aRC > bRC
}

// pick chooses the newest eligible release: not a draft, tag didle-v*, and a
// release candidate only when channel is rc.
func pick(rels []ghRelease, channel string) *ghRelease {
	var best *ghRelease
	var bBase string
	var bRC int
	var bIsRC bool
	for i := range rels {
		r := &rels[i]
		base, rc, isRC, ok := tagInfo(r.Tag)
		if !ok || r.Draft {
			continue
		}
		if (isRC || r.Prerelease) && channel != ChannelRC {
			continue
		}
		if best == nil || newer(base, rc, isRC, bBase, bRC, bIsRC) {
			best, bBase, bRC, bIsRC = r, base, rc, isRC
		}
	}
	return best
}

// Check lists the releases (If-None-Match etag), picks the newest one the
// channel allows, fetches its MANIFEST.json and signature (size-capped) and
// verifies the signature BEFORE parsing or believing anything. channel is the
// update_channel setting: "rc" shows release candidates, anything else is
// stable only. On any failure the returned etag is the one passed in, so a
// bad signature never moves the cache forward. The caller applies Admit.
func (c *Client) Check(ctx context.Context, etag, channel string) (Release, string, error) {
	base := c.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	repo := c.Repo
	if repo == "" {
		repo = DefaultRepo
	}
	hdr := map[string]string{"Accept": "application/vnd.github+json"}
	if etag != "" {
		hdr["If-None-Match"] = etag
	}
	resp, err := c.get(ctx, base+"/repos/"+repo+"/releases?per_page=30", hdr)
	if err != nil {
		return Release{}, etag, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotModified:
		return Release{NotModified: true}, etag, nil
	case http.StatusOK:
	case http.StatusForbidden, http.StatusNotFound:
		return Release{}, etag, fmt.Errorf("releases list: HTTP %d (access refused or repository not found)", resp.StatusCode)
	default:
		return Release{}, etag, fmt.Errorf("releases list: HTTP %d", resp.StatusCode)
	}
	newETag := resp.Header.Get("ETag")
	body, err := readCapped(resp.Body, maxListBytes)
	if err != nil {
		return Release{}, etag, err
	}
	var rels []ghRelease
	if err := json.Unmarshal(body, &rels); err != nil {
		return Release{}, etag, fmt.Errorf("releases list: %w", err)
	}
	best := pick(rels, channel)
	if best == nil {
		return Release{}, etag, ErrNoRelease
	}
	r := Release{Tag: best.Tag, assets: map[string]string{}}
	for _, a := range best.Assets {
		r.assets[a.Name] = a.URL
	}
	raw, err := c.small(ctx, r, ManifestName, MaxManifestBytes)
	if err != nil {
		return Release{}, etag, err
	}
	sig, err := c.small(ctx, r, SigName, maxSigBytes)
	if err != nil {
		return Release{}, etag, err
	}
	m, err := Verify(raw, sig)
	if err != nil {
		return Release{}, etag, err
	}
	if err := m.matchesTag(best.Tag); err != nil {
		return Release{}, etag, err
	}
	r.Manifest = m
	return r, newETag, nil
}

// matchesTag stops a validly signed old manifest being attached to a newer
// tag. The release workflow only makes plain didle-vX.Y.Z tags and takes the
// channel from release.json, so a plain tag carries either channel (the
// GitHub prerelease flag, applied in pick, keeps rc away from stable clients,
// and Admit refuses an rc manifest for a stable install). A -rcN tag can only
// hold an rc manifest.
func (m Manifest) matchesTag(tag string) error {
	base, _, isRC, _ := tagInfo(tag)
	if m.Version != base {
		return fmt.Errorf("manifest version %s does not match release tag %s", m.Version, tag)
	}
	if isRC && m.Channel != ChannelRC {
		return fmt.Errorf("manifest channel %q does not match release tag %s", m.Channel, tag)
	}
	return nil
}

func (c *Client) small(ctx context.Context, r Release, name string, limit int64) ([]byte, error) {
	u, ok := r.assets[name]
	if !ok {
		return nil, fmt.Errorf("release %s has no asset %s", r.Tag, name)
	}
	resp, err := c.get(ctx, u, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", name, resp.StatusCode)
	}
	return readCapped(resp.Body, limit)
}

// Download fetches the archive a verified manifest lists for goos/arch into
// dir and returns its path. The signed size is a hard cap (a lying server
// cannot fill the disk), SHA-256 is computed while streaming, and on any
// mismatch the partial file is deleted. progress, if set, gets the byte count
// so far. Only call this on a click.
func (c *Client) Download(ctx context.Context, r Release, goos, arch, dir string, progress func(n int64)) (string, error) {
	a, err := r.Manifest.PickAsset(goos, arch)
	if err != nil {
		return "", err
	}
	u, ok := r.assets[a.Name]
	if !ok {
		return "", fmt.Errorf("release %s has no asset %s", r.Tag, a.Name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	resp, err := c.get(ctx, u, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", a.Name, resp.StatusCode)
	}
	if resp.ContentLength > a.Size {
		return "", fmt.Errorf("%w: server announces %d bytes, manifest says %d", ErrSize, resp.ContentLength, a.Size)
	}
	final := filepath.Join(dir, a.Name)
	part := final + ".part"
	f, err := os.Create(part)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	var n int64
	pr := &countWriter{fn: progress}
	copied, cerr := io.Copy(io.MultiWriter(f, h, pr), io.LimitReader(resp.Body, a.Size+1))
	n = copied
	if cerr == nil {
		cerr = f.Sync()
	}
	if e := f.Close(); cerr == nil {
		cerr = e
	}
	fail := func(err error) (string, error) {
		os.Remove(part)
		return "", err
	}
	switch {
	case cerr != nil:
		return fail(fmt.Errorf("download %s: %w", a.Name, cerr))
	case n > a.Size:
		return fail(fmt.Errorf("%w: more than %d bytes", ErrSize, a.Size))
	case n < a.Size:
		return fail(fmt.Errorf("%w: got %d of %d bytes (truncated)", ErrSize, n, a.Size))
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != a.SHA256 {
		return fail(fmt.Errorf("%w: expected %s, got %s", ErrHash, a.SHA256, got))
	}
	if err := os.Rename(part, final); err != nil {
		return fail(err)
	}
	return final, nil
}

type countWriter struct {
	n  int64
	fn func(int64)
}

func (w *countWriter) Write(p []byte) (int, error) {
	w.n += int64(len(p))
	if w.fn != nil {
		w.fn(w.n)
	}
	return len(p), nil
}
