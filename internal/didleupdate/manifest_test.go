package didleupdate

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/selfupdate"
)

const hex64 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func sample() Manifest {
	return Manifest{
		Schema: SchemaVersion, Kind: Kind, Version: "0.2.0", Seq: 5,
		Issued: "2026-12-01T10:00:00Z", Channel: ChannelStable, Notes: "a <b> & c",
		MinUpdatableFrom: "0.1.0", DataSchema: 1,
		Source: Source{Bot: "didle-v0.2.0", Engine: "didle-v0.2.0", Offer: "SOURCE.txt"},
		Assets: []Asset{
			{OS: "windows", Arch: "x86_64", Name: "didle-0.2.0-windows-x86_64.zip", SHA256: hex64, Size: 10, UnpackedSize: 20},
			{OS: "linux", Arch: "x86_64", Name: "didle-0.2.0-linux-x86_64.tar.gz", SHA256: hex64, Size: 11, UnpackedSize: 21},
		},
		Revoke: Revoke{Versions: []string{"0.1.1", "0.1.0"}},
	}
}

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := selfupdate.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestCanonicalBytesStable(t *testing.T) {
	a, err := sample().Marshal()
	if err != nil {
		t.Fatal(err)
	}
	m2 := sample()
	m2.Assets[0], m2.Assets[1] = m2.Assets[1], m2.Assets[0]
	m2.Revoke.Versions[0], m2.Revoke.Versions[1] = m2.Revoke.Versions[1], m2.Revoke.Versions[0]
	b, err := m2.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("input order changed the canonical bytes")
	}
	if bytes.Index(a, []byte("linux")) > bytes.Index(a, []byte("windows")) {
		t.Fatal("assets not sorted by os")
	}
	if !bytes.Contains(a, []byte("a <b> & c")) || a[len(a)-1] != '\n' {
		t.Fatal("html escaped or no trailing newline")
	}
	m, err := Parse(a)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := m.Marshal()
	if !bytes.Equal(a, c) {
		t.Fatal("parse then marshal is not a fixed point")
	}
}

func TestStrictDecodeAndValidate(t *testing.T) {
	good, _ := sample().Marshal()
	g := string(good)
	cases := []struct{ name, in string }{
		{"unknown field", strings.Replace(g, `"kind"`, `"extra": 1, "kind"`, 1)},
		{"trailing data", g + "{}"},
		{"container schema", strings.Replace(g, `"schema": 2`, `"schema": 1`, 1)},
		{"wrong kind", strings.Replace(g, Kind, "other", 1)},
		{"bad version", strings.Replace(g, `"version": "0.2.0"`, `"version": "0.2"`, 1)},
		{"zero seq", strings.Replace(g, `"seq": 5`, `"seq": 0`, 1)},
		{"bad channel", strings.Replace(g, `"stable"`, `"beta"`, 1)},
		{"bad issued", strings.Replace(g, "2026-12-01T10:00:00Z", "yesterday", 1)},
		{"unknown os", strings.Replace(g, `"os": "linux"`, `"os": "plan9"`, 1)},
		{"unknown arch", strings.Replace(g, `"arch": "x86_64"`, `"arch": "z80"`, 1)},
		{"path in name", strings.Replace(g, `didle-0.2.0-linux-x86_64.tar.gz`, `../didle-0.2.0-linux-x86_64.tar.gz`, 1)},
		{"backslash name", strings.Replace(g, `didle-0.2.0-linux-x86_64.tar.gz`, `a\\didle.tar.gz`, 1)},
		{"wrong ext", strings.Replace(g, `x86_64.tar.gz`, `x86_64.zip`, 1)},
		{"upper hex", strings.Replace(g, hex64, strings.ToUpper(hex64), 1)},
		{"short hash", strings.Replace(g, hex64, hex64[:63], 1)},
		{"size cap", strings.Replace(g, `"size": 10`, `"size": 629145601`, 1)},
		{"revoke bad", strings.Replace(g, `"0.1.1"`, `"x"`, 1)},
		{"empty", ""},
	}
	for _, c := range cases {
		if _, err := Parse([]byte(c.in)); err == nil {
			t.Errorf("%s: accepted", c.name)
		}
	}
	if _, err := Parse(good); err != nil {
		t.Fatalf("good manifest refused: %v", err)
	}
	dup := sample()
	dup.Assets[1].OS, dup.Assets[1].Name = "windows", "didle-0.2.0-windows-x86_64-b.zip"
	if _, err := dup.Marshal(); err == nil {
		t.Error("duplicate os/arch accepted")
	}
}

func TestPickAsset(t *testing.T) {
	m := sample()
	for _, c := range []struct {
		os, arch, name string
		ok             bool
	}{
		{"linux", "x86_64", "didle-0.2.0-linux-x86_64.tar.gz", true},
		{"windows", "x86_64", "didle-0.2.0-windows-x86_64.zip", true},
		{"darwin", "x86_64", "", false},
		{"linux", "arm64", "", false},
	} {
		a, err := m.PickAsset(c.os, c.arch)
		if (err == nil) != c.ok || a.Name != c.name {
			t.Errorf("%s/%s: %v %q", c.os, c.arch, err, a.Name)
		}
	}
}

func TestVerify(t *testing.T) {
	pub, priv := newKey(t)
	otherPub, otherPriv := newKey(t)
	raw, _ := sample().Marshal()
	sig := selfupdate.Sign(priv, raw)
	defer ReplaceKeys(pub)()

	if m, err := Verify(raw, sig); err != nil || m.Version != "0.2.0" {
		t.Fatalf("good: %v", err)
	}
	tampered := bytes.Replace(raw, []byte(`"seq": 5`), []byte(`"seq": 6`), 1)
	if _, err := Verify(tampered, sig); !errors.Is(err, selfupdate.ErrBadSignature) {
		t.Errorf("tampered: %v", err)
	}
	if _, err := Verify(raw, selfupdate.Sign(otherPriv, raw)); !errors.Is(err, selfupdate.ErrBadSignature) {
		t.Errorf("wrong key: %v", err)
	}
	if _, err := Verify(raw, []byte("not base64!")); !errors.Is(err, selfupdate.ErrBadSignature) {
		t.Errorf("garbage sig: %v", err)
	}
	// Validly signed but strictly invalid bytes: signature passes, parse refuses.
	bad := append([]byte(nil), raw...)
	bad = bytes.Replace(bad, []byte(`"kind"`), []byte(`"extra": 1, "kind"`), 1)
	if _, err := Verify(bad, selfupdate.Sign(priv, bad)); err == nil || errors.Is(err, selfupdate.ErrBadSignature) {
		t.Errorf("signed unknown field: %v", err)
	}
	// Rotation: either of two keys verifies.
	ReplaceKeys(otherPub, pub)
	if _, err := Verify(raw, sig); err != nil {
		t.Errorf("second key: %v", err)
	}
	ReplaceKeys()
	if _, err := Verify(raw, sig); !errors.Is(err, ErrNoKeys) {
		t.Errorf("no keys: %v", err)
	}
}

func TestEmbeddedSetShipsNoRealKey(t *testing.T) {
	keys, err := EmbeddedKeys()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) > MaxKeys {
		t.Fatalf("%d embedded keys", len(keys))
	}
}

// The stand-alone line reuses the updater key (user decision 2026-12-01):
// the embedded file must stay a byte copy of the container's current key.
func TestEmbeddedKeyIsContainerCurrent(t *testing.T) {
	want, err := os.ReadFile(filepath.FromSlash("../../deploy/d2d-container/pubkeys/current.pub"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("not run from a source checkout (the repo file is absent)")
	}
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("pubkeys/container-current.pub")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("pubkeys/container-current.pub differs from deploy/d2d-container/pubkeys/current.pub")
	}
	if keys, err := EmbeddedKeys(); err != nil || len(keys) != 1 {
		t.Fatalf("embedded keys: %d, %v", len(keys), err)
	}
}

func TestReplaceKeysTooMany(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	p, _ := newKey(t)
	ReplaceKeys(p, p, p)
}

func TestAdmit(t *testing.T) {
	in := Install{Version: "0.1.0", DataSchema: 1}
	rcIn := Install{Version: "0.2.0", DataSchema: 1, Channel: ChannelRC}
	mut := func(f func(*Manifest)) Manifest {
		m := sample()
		m.Revoke = Revoke{Versions: []string{}}
		f(&m)
		return m
	}
	cases := []struct {
		name  string
		m     Manifest
		in    Install
		floor Floor
		want  error
	}{
		{"ok", mut(func(*Manifest) {}), in, Floor{Seq: 4, Version: "0.1.0"}, nil},
		{"seq below floor", mut(func(*Manifest) {}), in, Floor{Seq: 6, Version: "0.1.0"}, ErrDowngrade},
		{"version below floor", mut(func(m *Manifest) { m.Version = "0.1.5" }), in, Floor{Seq: 1, Version: "0.1.9"}, ErrDowngrade},
		{"same version", mut(func(m *Manifest) { m.Version = "0.1.0" }), in, Floor{}, ErrNotNewer},
		{"older version, no floor", mut(func(m *Manifest) { m.Version = "0.0.9"; m.MinUpdatableFrom = "0.0.1" }), in, Floor{}, ErrNotNewer},
		{"revoked itself", mut(func(m *Manifest) { m.Revoke.Versions = []string{"0.2.0"} }), in, Floor{}, ErrRevoked},
		{"below revoke floor", mut(func(m *Manifest) { m.Revoke.MinVersion = "0.3.0" }), in, Floor{}, ErrRevoked},
		{"rc hidden on stable", mut(func(m *Manifest) { m.Channel = ChannelRC }), in, Floor{}, ErrChannel},
		{"rc shown on rc", mut(func(m *Manifest) { m.Channel = ChannelRC }), Install{Version: "0.1.0", DataSchema: 1, Channel: ChannelRC}, Floor{}, nil},
		// Same x.y.z: the seq orders rc1 -> rc2 and rc -> stable, in both directions.
		{"rc1 to rc2", mut(func(m *Manifest) { m.Channel = ChannelRC; m.Seq = 6 }), rcIn, Floor{Seq: 5, Version: "0.2.0"}, nil},
		{"rc to its stable", mut(func(m *Manifest) { m.Seq = 6 }), rcIn, Floor{Seq: 5, Version: "0.2.0"}, nil},
		{"stable user takes the stable of the same version", mut(func(m *Manifest) { m.Seq = 6 }), Install{Version: "0.2.0", DataSchema: 1}, Floor{Seq: 5, Version: "0.2.0"}, nil},
		{"rc2 back to rc1 (downgrade)", mut(func(m *Manifest) { m.Channel = ChannelRC; m.Seq = 5 }), rcIn, Floor{Seq: 6, Version: "0.2.0"}, ErrDowngrade},
		{"same release replayed", mut(func(m *Manifest) { m.Channel = ChannelRC }), rcIn, Floor{Seq: 5, Version: "0.2.0"}, ErrNotNewer},
		{"same version, no floor recorded", mut(func(m *Manifest) { m.Channel = ChannelRC; m.Seq = 6 }), rcIn, Floor{}, ErrNotNewer},
		{"same version, floor of another version", mut(func(m *Manifest) { m.Channel = ChannelRC; m.Seq = 6 }), rcIn, Floor{Seq: 3, Version: "0.1.9"}, ErrNotNewer},
		{"same version rc hidden on stable", mut(func(m *Manifest) { m.Channel = ChannelRC; m.Seq = 6 }), Install{Version: "0.2.0", DataSchema: 1}, Floor{Seq: 5, Version: "0.2.0"}, ErrChannel},
		{"too old", mut(func(m *Manifest) { m.MinUpdatableFrom = "0.1.5" }), in, Floor{}, ErrTooOld},
		{"data newer", mut(func(*Manifest) {}), Install{Version: "0.1.0", DataSchema: 2}, Floor{}, ErrDataSchema},
	}
	for _, c := range cases {
		err := c.m.Admit(c.in, c.floor)
		if !errors.Is(err, c.want) || (c.want == nil && err != nil) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}

func TestRevokedCurrentAndAdvance(t *testing.T) {
	m := sample()
	if !m.InstalledRevoked("0.1.0") || m.InstalledRevoked("0.1.9") {
		t.Fatal("InstalledRevoked wrong")
	}
	f := Floor{Seq: 9, Version: "0.5.0"}.Advance(m)
	if f.Seq != 9 || f.Version != "0.5.0" {
		t.Fatalf("floor lowered: %+v", f)
	}
	f = Floor{}.Advance(m)
	if f.Seq != 5 || f.Version != "0.2.0" {
		t.Fatalf("floor not raised: %+v", f)
	}
}
