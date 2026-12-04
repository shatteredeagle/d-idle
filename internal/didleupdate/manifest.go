// Package didleupdate is the stand-alone (portable bundle) self-update line:
// the schema-2 manifest, its verification and the rules that decide whether a
// release may replace the running one. Design:
// docs/design/standalone-selfupdate-2026-12-01.md. Signing, key files and
// x.y.z versions come from internal/selfupdate, which this package never edits.
package didleupdate

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/selfupdate"
)

const (
	// SchemaVersion differs from the container manifest (1) so neither line
	// can parse the other's manifest as its own.
	SchemaVersion = 2
	// Kind marks a manifest of the portable line.
	Kind = "didle-portable"
	// MaxManifestBytes caps what a parser or fetcher reads.
	MaxManifestBytes = 1 << 20
	// MaxAssetSize is the hard cap for one archive (design 3; real size U).
	MaxAssetSize = 600 << 20
	// ManifestName and SigName are the release asset names.
	ManifestName = "MANIFEST.json"
	SigName      = "MANIFEST.json.sig"
)

// Channels a release may carry.
const (
	ChannelStable = "stable"
	ChannelRC     = "rc"
)

// platforms is the data table of supported os/arch pairs and the archive
// extension each one ships. Adding a platform is one row.
var platforms = map[string][]string{
	"linux":   {".tar.gz"},
	"windows": {".zip"},
	"darwin":  {".tar.gz"},
}

// arches are the manifest's arch names (Go's amd64 is x86_64 here; arm64 is Go's own name). Only darwin ships arm64.
var arches = map[string]bool{"x86_64": true, "arm64": true}

// Source names the corresponding source of a release (GPL offer).
type Source struct {
	Bot    string `json:"bot"`
	Engine string `json:"d2d"`
	Offer  string `json:"offer"`
}

// Asset is one platform archive.
type Asset struct {
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	Name         string `json:"name"`
	SHA256       string `json:"sha256"`
	Size         int64  `json:"size"`
	UnpackedSize int64  `json:"unpacked_size"`
}

// Revoke is the revocation block of an accepted manifest.
type Revoke struct {
	Versions   []string `json:"versions"`
	MinVersion string   `json:"min_version"`
}

// Manifest is MANIFEST.json of the portable line. The signature covers its
// exact bytes.
type Manifest struct {
	Schema           int     `json:"schema"`
	Kind             string  `json:"kind"`
	Version          string  `json:"version"`
	Seq              int64   `json:"seq"`
	Issued           string  `json:"issued"`
	Channel          string  `json:"channel"`
	Notes            string  `json:"notes"`
	MinUpdatableFrom string  `json:"min_updatable_from"`
	DataSchema       int     `json:"data_schema"`
	Source           Source  `json:"source"`
	Assets           []Asset `json:"assets"`
	Revoke           Revoke  `json:"revoke"`
}

// Parse decodes and validates manifest bytes. Unknown fields and trailing
// data are errors: a field this code does not know may carry a rule it would
// skip.
func Parse(b []byte) (Manifest, error) {
	var m Manifest
	if len(b) > MaxManifestBytes {
		return m, errors.New("manifest: too large")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("manifest: %w", err)
	}
	if d.More() {
		return Manifest{}, errors.New("manifest: trailing data")
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// Marshal renders the canonical bytes: assets sorted by os then arch, revoke
// versions sorted, two-space indent, trailing newline, no HTML escaping. The
// same input always gives the same bytes, so a signature is reproducible.
func (m Manifest) Marshal() ([]byte, error) {
	c := m
	c.Assets = append([]Asset(nil), m.Assets...)
	sort.Slice(c.Assets, func(i, j int) bool {
		if c.Assets[i].OS != c.Assets[j].OS {
			return c.Assets[i].OS < c.Assets[j].OS
		}
		return c.Assets[i].Arch < c.Assets[j].Arch
	})
	c.Revoke.Versions = append([]string{}, m.Revoke.Versions...)
	sort.Strings(c.Revoke.Versions)
	if err := c.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(c); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Validate checks the schema and every field a consumer relies on.
func (m Manifest) Validate() error {
	if m.Schema != SchemaVersion {
		return fmt.Errorf("manifest: schema %d, want %d", m.Schema, SchemaVersion)
	}
	if m.Kind != Kind {
		return fmt.Errorf("manifest: kind %q, want %q", m.Kind, Kind)
	}
	if _, err := selfupdate.ParseVersion(m.Version); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	if m.Seq < 1 {
		return errors.New("manifest: seq must be >= 1")
	}
	if _, err := time.Parse(time.RFC3339, m.Issued); err != nil {
		return errors.New("manifest: issued must be RFC 3339")
	}
	if m.Channel != ChannelStable && m.Channel != ChannelRC {
		return fmt.Errorf("manifest: unknown channel %q", m.Channel)
	}
	if _, err := selfupdate.ParseVersion(m.MinUpdatableFrom); err != nil {
		return fmt.Errorf("manifest: min_updatable_from: %w", err)
	}
	if m.DataSchema < 1 {
		return errors.New("manifest: data_schema must be >= 1")
	}
	if m.Source.Bot == "" || m.Source.Engine == "" || m.Source.Offer == "" {
		return errors.New("manifest: source.bot, source.d2d and source.offer are required")
	}
	if len(m.Assets) == 0 {
		return errors.New("manifest: no assets")
	}
	seen := map[string]bool{}
	names := map[string]bool{}
	for _, a := range m.Assets {
		if err := a.validate(); err != nil {
			return fmt.Errorf("manifest: asset %s/%s: %w", a.OS, a.Arch, err)
		}
		key := a.OS + "/" + a.Arch
		if seen[key] {
			return fmt.Errorf("manifest: duplicate asset for %s", key)
		}
		if names[a.Name] {
			return fmt.Errorf("manifest: duplicate asset name %q", a.Name)
		}
		seen[key], names[a.Name] = true, true
	}
	for _, v := range m.Revoke.Versions {
		if _, err := selfupdate.ParseVersion(v); err != nil {
			return fmt.Errorf("manifest: revoke: %w", err)
		}
	}
	if m.Revoke.MinVersion != "" {
		if _, err := selfupdate.ParseVersion(m.Revoke.MinVersion); err != nil {
			return fmt.Errorf("manifest: revoke.min_version: %w", err)
		}
	}
	return nil
}

func (a Asset) validate() error {
	exts, ok := platforms[a.OS]
	if !ok {
		return fmt.Errorf("unknown os %q", a.OS)
	}
	if !arches[a.Arch] {
		return fmt.Errorf("unknown arch %q", a.Arch)
	}
	if (a.OS == "darwin") != (a.Arch == "arm64") {
		return fmt.Errorf("unsupported platform %s/%s (shipped: linux/x86_64, windows/x86_64, darwin/arm64)", a.OS, a.Arch)
	}
	if a.Name == "" || a.Name != path.Base(a.Name) || strings.ContainsAny(a.Name, `\/:`) || a.Name == "." || a.Name == ".." {
		return errors.New("name must be a plain file name")
	}
	okExt := false
	for _, e := range exts {
		okExt = okExt || strings.HasSuffix(a.Name, e)
	}
	if !okExt {
		return fmt.Errorf("name %q must end in %s", a.Name, strings.Join(exts, " or "))
	}
	if len(a.SHA256) != 64 {
		return errors.New("sha256 must be 64 hex characters")
	}
	if _, err := hex.DecodeString(a.SHA256); err != nil || a.SHA256 != strings.ToLower(a.SHA256) {
		return errors.New("sha256 must be lower-case hex")
	}
	if a.Size < 1 || a.Size > MaxAssetSize {
		return fmt.Errorf("size %d outside 1..%d", a.Size, int64(MaxAssetSize))
	}
	if a.UnpackedSize < 1 {
		return errors.New("unpacked_size must be >= 1")
	}
	return nil
}

// PickAsset returns the archive for os/arch, or an error naming them.
func (m Manifest) PickAsset(goos, arch string) (Asset, error) {
	for _, a := range m.Assets {
		if a.OS == goos && a.Arch == arch {
			return a, nil
		}
	}
	return Asset{}, fmt.Errorf("no asset for %s/%s in version %s", goos, arch, m.Version)
}

// Bans reports whether this revoke block bans v (listed, or below the floor).
func (r Revoke) Bans(v string) bool {
	for _, x := range r.Versions {
		if selfupdate.CompareVersions(x, v) == 0 {
			return true
		}
	}
	return r.MinVersion != "" && selfupdate.CompareVersions(v, r.MinVersion) < 0
}

// Summary is the human text d2sign-style tools print before a person signs.
func (m Manifest) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "didle %s (seq %d, channel %s, issued %s)\n", m.Version, m.Seq, m.Channel, m.Issued)
	fmt.Fprintf(&b, "updatable from %s, data_schema %d\n", m.MinUpdatableFrom, m.DataSchema)
	fmt.Fprintf(&b, "source: bot %s, d2d %s, offer %s\n", m.Source.Bot, m.Source.Engine, m.Source.Offer)
	for _, a := range m.Assets {
		fmt.Fprintf(&b, "  %s/%s %s %d bytes (unpacked %d) sha256 %s\n", a.OS, a.Arch, a.Name, a.Size, a.UnpackedSize, a.SHA256)
	}
	if len(m.Revoke.Versions) > 0 || m.Revoke.MinVersion != "" {
		fmt.Fprintf(&b, "revokes: %v, below %q\n", m.Revoke.Versions, m.Revoke.MinVersion)
	}
	return b.String()
}
