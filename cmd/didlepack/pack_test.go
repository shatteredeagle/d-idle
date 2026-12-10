package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/didleupdate"
)

const hash40 = "0123456789abcdef0123456789abcdef01234567"

func write(t *testing.T, p, s string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// fake builds fake inputs; the contents are not real binaries.
func fake(t *testing.T) Inputs {
	d := t.TempDir()
	in := Inputs{
		Out: filepath.Join(d, "out"), Version: "0.1.0",
		Didle: write(t, d+"/in/didle", "didle"), D2Bot: write(t, d+"/in/d2bot", "bot"),
		D2DView: write(t, d+"/in/d2dview", "tap"), D2D: write(t, d+"/in/d2d", "engine"),
		Libs:     []string{write(t, d+"/in/libSDL3.so.0", "sdl"), write(t, d+"/in/libopenal.so.1", "al")},
		Licenses: d + "/lic", Overlay: d + "/ov",
		D2DRepo: "https://example.invalid/d2d", D2DCommit: hash40, D2DTag: "didle-line-1",
		BotRepo: "https://example.invalid/bot", BotCommit: strings.Repeat("ab", 20),
	}
	write(t, d+"/lic/GPL-3.0.txt", "gpl text")
	write(t, d+"/lic/SDL3.txt", "zlib text")
	write(t, d+"/ov/excel/Misc.txt", "code\tname\nmrk\tMark\n")
	write(t, d+"/ov/excel/CubeMain.txt", "description\n")
	return in
}

func TestAssemble(t *testing.T) {
	in := fake(t)
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	for rel, mode := range map[string]os.FileMode{
		"didle": 0o755, "bin/d2bot": 0o755, "bin/d2dview": 0o755, "d2d/d2d": 0o755,
		"d2d/overlay/excel/Misc.txt": 0o644, "d2d/overlay/excel/CubeMain.txt": 0o644, "d2d/lib/libSDL3.so.0": 0o644, "d2d/lib/libopenal.so.1": 0o644,
		"licenses/GPL-3.0.txt": 0o644, "licenses/SDL3.txt": 0o644, "SOURCE.txt": 0o644, "VERSION": 0o644,
	} {
		fi, err := os.Stat(filepath.Join(in.Out, rel))
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		if fi.Mode().Perm() != mode {
			t.Errorf("%s mode %v, want %v", rel, fi.Mode().Perm(), mode)
		}
	}
	b, _ := os.ReadFile(in.Out + "/SOURCE.txt")
	s := string(b)
	for _, want := range []string{"commit " + hash40, "tag didle-line-1", "https://example.invalid/d2d", "commit " + in.BotCommit, "three years"} {
		if !strings.Contains(s, want) {
			t.Errorf("SOURCE.txt lacks %q:\n%s", want, s)
		}
	}
	if e, _ := os.ReadFile(in.Out + "/d2d/d2d"); string(e) != "engine" {
		t.Errorf("d2d copied wrong: %q", e)
	}
}

func TestAssembleRefusals(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Inputs)
		want string
	}{
		{"short commit", func(i *Inputs) { i.D2DCommit = "abc123" }, "40 digit"},
		{"upper case commit", func(i *Inputs) { i.BotCommit = strings.ToUpper(hash40) }, "40 digit"},
		{"http repo", func(i *Inputs) { i.D2DRepo = "http://x" }, "https"},
		{"no d2d", func(i *Inputs) { i.D2D = "/nope" }, "--d2d"},
		{"no gpl text", func(i *Inputs) { os.Remove(i.Licenses + "/GPL-3.0.txt") }, "GPL-3.0.txt"},
		{"no overlay", func(i *Inputs) { i.Overlay = "" }, "--overlay"},
		{"empty overlay", func(i *Inputs) {
			os.Remove(i.Overlay + "/excel/Misc.txt")
			os.Remove(i.Overlay + "/excel/CubeMain.txt")
		}, "--overlay"},
		{"bad version", func(i *Inputs) { i.Version = "../x" }, "--version"},
		{"duplicate lib name", func(i *Inputs) {
			i.Libs = append(i.Libs, write(t, filepath.Dir(i.Out)+"/other/libSDL3.so.0", "x"))
		}, "two --lib"},
	}
	for _, c := range cases {
		in := fake(t)
		c.mut(&in)
		err := Assemble(in)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v, want %q", c.name, err, c.want)
		}
		if _, e := os.Stat(in.Out); e == nil {
			t.Errorf("%s: half-built folder left behind", c.name)
		}
	}
	in := fake(t)
	os.MkdirAll(in.Out, 0o755)
	if err := Assemble(in); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("existing out: %v", err)
	}
}

func listTar(t *testing.T, file string) (names []string, modes map[string]int64) {
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	modes = map[string]int64{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, h.Name)
		modes[h.Name] = h.Mode
		if h.Uid != 0 || h.ModTime.Unix() != 0 {
			t.Errorf("%s: uid %d mtime %v not normalised", h.Name, h.Uid, h.ModTime)
		}
	}
}

func TestTarDeterministic(t *testing.T) {
	in := fake(t)
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(t.TempDir(), "a.tgz"), filepath.Join(t.TempDir(), "b.tgz")
	if err := WriteTarGz(in.Out, "didle-0.1.0", a); err != nil {
		t.Fatal(err)
	}
	later := time.Unix(1700000000, 0) // file times must not matter
	os.Chtimes(in.Out+"/VERSION", later, later)
	if err := WriteTarGz(in.Out, "didle-0.1.0", b); err != nil {
		t.Fatal(err)
	}
	ba, _ := os.ReadFile(a)
	bb, _ := os.ReadFile(b)
	if !bytes.Equal(ba, bb) {
		t.Error("two tarballs of the same folder differ")
	}
	names, modes := listTar(t, a)
	if len(names) == 0 {
		t.Fatal("empty tarball")
	}
	for _, n := range names {
		if !strings.HasPrefix(n, "didle-0.1.0/") {
			t.Errorf("entry outside the top folder: %s", n)
		}
	}
	if modes["didle-0.1.0/d2d/d2d"] != 0o755 || modes["didle-0.1.0/SOURCE.txt"] != 0o644 {
		t.Errorf("modes %v", modes)
	}
}

func TestRunFlags(t *testing.T) {
	in := fake(t)
	var out, errb bytes.Buffer
	tgz := filepath.Join(t.TempDir(), "x.tgz")
	args := []string{"--out", in.Out, "--version", in.Version, "--didle", in.Didle, "--d2bot", in.D2Bot, "--d2dview", in.D2DView,
		"--d2d", in.D2D, "--lib", in.Libs[0], "--lib", in.Libs[1], "--licenses", in.Licenses, "--overlay", in.Overlay, "--d2d-repo", in.D2DRepo,
		"--d2d-commit", in.D2DCommit, "--bot-repo", in.BotRepo, "--bot-commit", in.BotCommit, "--tar", tgz}
	if c := run(args, &out, &errb); c != 0 {
		t.Fatalf("exit %d: %s", c, errb.String())
	}
	if _, err := os.Stat(tgz); err != nil {
		t.Fatal(err)
	}
	if c := run(args, &out, &errb); c != 64 {
		t.Errorf("second run into an existing folder: exit %d", c)
	}
}

func TestDefaultVersion(t *testing.T) {
	if v := defaultVersion(); !versionRE.MatchString(v) {
		t.Errorf("default version %q would be refused", v)
	}
}

// The VERSION file didlepack writes must read back as the bare version through the reader the updater uses
// (drill 0.1.2 B1: line 1 was "bundle 0.1.2").
func TestVersionFileRoundTrip(t *testing.T) {
	in := fake(t)
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(in.Out, "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(b), "\n")
	if first != in.Version {
		t.Fatalf("VERSION line 1 = %q, want %q", first, in.Version)
	}
	if got := didleupdate.ParseVersionFile(b); got != in.Version {
		t.Fatalf("ParseVersionFile = %q, want %q", got, in.Version)
	}
}

func TestAssembleDarwin(t *testing.T) {
	in := fake(t)
	in.OS = "darwin"
	in.Libs = []string{write(t, filepath.Dir(in.D2D)+"/libSDL3.0.dylib", "sdl"), write(t, filepath.Dir(in.D2D)+"/libstorm.9.30.0.dylib", "st")}
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	// Same layout as Linux, no .exe names; d2d finds its dylibs through @executable_path/lib (V: macos-m1-engine doc, otool).
	for _, rel := range []string{"didle", "bin/d2bot", "bin/d2dview", "d2d/d2d", "d2d/lib/libSDL3.0.dylib", "d2d/lib/libstorm.9.30.0.dylib", "licenses/GPL-3.0.txt", "VERSION"} {
		if _, err := os.Stat(filepath.Join(in.Out, rel)); err != nil {
			t.Errorf("%s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(in.Out, "didle.exe")); err == nil {
		t.Error("darwin bundle has a .exe")
	}
}
