package didleupdate

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// sampleMac is sample() plus the darwin/arm64 archive the optional mac release job adds (fixture, no network).
func sampleMac() Manifest {
	m := sample()
	m.Assets = append(m.Assets, Asset{OS: "darwin", Arch: "arm64", Name: "didle-0.2.0-darwin-arm64.tar.gz", SHA256: hex64, Size: 12, UnpackedSize: 22})
	return m
}

func TestDarwinArm64Manifest(t *testing.T) {
	m := sampleMac()
	raw, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, err := got.PickAsset("darwin", "arm64")
	if err != nil || a.Name != "didle-0.2.0-darwin-arm64.tar.gz" {
		t.Fatalf("pick darwin/arm64: %v %+v", err, a)
	}
	// The other platforms still resolve to their own archives, and a Mac never gets the Linux or Windows one.
	for _, c := range [][2]string{{"linux", "x86_64"}, {"windows", "x86_64"}} {
		if x, err := got.PickAsset(c[0], c[1]); err != nil || strings.Contains(x.Name, "darwin") {
			t.Errorf("%v: %v %q", c, err, x.Name)
		}
	}
	if _, err := got.PickAsset("darwin", "x86_64"); err == nil {
		t.Error("an Intel Mac must not get the arm64 archive")
	}
	if _, err := sample().PickAsset("darwin", "arm64"); err == nil {
		t.Error("a manifest without a darwin asset must report none")
	}
}

func TestDarwinPlatformRules(t *testing.T) {
	for name, a := range map[string]Asset{
		"darwin x86_64": {OS: "darwin", Arch: "x86_64", Name: "didle-0.2.0-darwin-x86_64.tar.gz"},
		"linux arm64":   {OS: "linux", Arch: "arm64", Name: "didle-0.2.0-linux-arm64.tar.gz"},
		"darwin zip":    {OS: "darwin", Arch: "arm64", Name: "didle-0.2.0-darwin-arm64.zip"},
	} {
		a.SHA256, a.Size, a.UnpackedSize = hex64, 1, 1
		m := sampleMac()
		m.Assets = []Asset{a}
		if _, err := m.Marshal(); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestDarwinEnvArch(t *testing.T) {
	// The launcher passes runtime.GOARCH: arm64 must stay arm64 (only amd64 is renamed).
	bundle := t.TempDir()
	env := map[string]string{EnvBundleDir: bundle}
	a, _, err := FromEnv(func(k string) string { return env[k] }, "0.1.0", "darwin", "arm64", nil)
	if err != nil || a == nil {
		t.Fatal(a, err)
	}
	if a.cfg.GOOS != "darwin" || a.cfg.Arch != "arm64" {
		t.Errorf("cfg %s/%s", a.cfg.GOOS, a.cfg.Arch)
	}
}

func TestDarwinAdapterDownloadsMacArchive(t *testing.T) {
	bundle, ar, _, _ := stageFixture(t, "0.2.0")
	m := sampleMac()
	m.Assets = m.Assets[:0:0]
	m.Assets = append(m.Assets, sampleMac().Assets[0], sampleMac().Assets[2]) // windows and darwin; the fixture archive is a tar.gz, as the darwin one is
	for i := range m.Assets {
		if m.Assets[i].OS == "darwin" {
			m.Assets[i].Name = filepath.Base(ar)
			m.Assets[i].Size, m.Assets[i].UnpackedSize = 100, 100
		}
	}
	ff := &fakeFetcher{rel: Release{Tag: "didle-v0.2.0", Manifest: m}, archive: ar}
	ad := NewAdapter(AdapterConfig{Fetcher: ff, Bundle: bundle, Running: "0.1.0", Install: Install{Version: "0.1.0", DataSchema: 1},
		GOOS: "darwin", Arch: "arm64"})
	ctx := context.Background()
	if err := ad.Check(ctx); err != nil {
		t.Fatal(err)
	}
	if err := ad.Download(ctx); err != nil {
		t.Fatal(err)
	}
	if r, err := ReadReady(bundle); err != nil || r.Version != "0.2.0" {
		t.Fatalf("ready = %+v, %v", r, err)
	}
	// The same manifest has nothing for an Intel Mac: the update must be refused with the platform named.
	ad2 := NewAdapter(AdapterConfig{Fetcher: ff, Bundle: t.TempDir(), Running: "0.1.0", Install: Install{Version: "0.1.0", DataSchema: 1},
		GOOS: "darwin", Arch: "x86_64"})
	if err := ad2.Check(ctx); err == nil && ad2.Status().Available != nil {
		t.Error("an Intel Mac was offered an update it cannot run")
	}
}
