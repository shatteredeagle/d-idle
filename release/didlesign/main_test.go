package main

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

func goodManifest(t *testing.T, dir string) string {
	t.Helper()
	m := didleupdate.Manifest{
		Schema: didleupdate.SchemaVersion, Kind: didleupdate.Kind, Version: "0.1.0", Seq: 1,
		Issued: "2026-12-01T00:00:00Z", Channel: didleupdate.ChannelRC, MinUpdatableFrom: "0.1.0", DataSchema: 1,
		Source: didleupdate.Source{Bot: "didle-v0.1.0", Engine: "didle-line-x", Offer: "SOURCE.txt"},
		Assets: []didleupdate.Asset{{OS: "linux", Arch: "x86_64", Name: "didle-0.1.0-linux-x86_64.tar.gz",
			SHA256: strings.Repeat("a", 64), Size: 10, UnpackedSize: 20}},
	}
	b, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "MANIFEST.json")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSignVerifyRoundTrip(t *testing.T) {
	dir := t.TempDir()
	pub, priv, err := selfupdate.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "k.pub"), selfupdate.EncodePublicKey(pub), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_KEY", string(selfupdate.EncodePrivateKey(priv)))
	m := goodManifest(t, dir)
	var out bytes.Buffer
	if err := run([]string{"sign", "-key-env", "TEST_KEY", "-in", m}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), string(selfupdate.EncodePrivateKey(priv))) {
		t.Fatal("key printed")
	}
	if err := run([]string{"verify", "-pub", filepath.Join(dir, "k.pub"), "-in", m}, &out); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(m)
	if err := os.WriteFile(m, bytes.Replace(b, []byte(`"seq": 1`), []byte(`"seq": 2`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"verify", "-pub", filepath.Join(dir, "k.pub"), "-in", m}, &out); err == nil {
		t.Fatal("tampered manifest verified")
	}
}

func TestSignRefusesOtherDocuments(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.json")
	if err := os.WriteFile(p, []byte(`{"schema":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_KEY", "unused")
	if err := run([]string{"sign", "-key-env", "TEST_KEY", "-in", p}, &bytes.Buffer{}); err == nil {
		t.Fatal("signed a non-manifest")
	}
}
