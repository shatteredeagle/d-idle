package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestAssembleWindows(t *testing.T) {
	in := fake(t)
	in.OS = "windows"
	in.Libs = []string{write(t, filepath.Dir(in.Didle)+"/SDL3.dll", "sdl"), write(t, filepath.Dir(in.Didle)+"/OpenAL32.dll", "al")}
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"d2d/overlay/excel/Misc.txt", "didle.exe", "bin/d2bot.exe", "bin/d2dview.exe", "d2d/d2d.exe", "d2d/SDL3.dll", "d2d/OpenAL32.dll", "licenses/GPL-3.0.txt"} {
		if _, err := os.Stat(filepath.Join(in.Out, rel)); err != nil {
			t.Errorf("%s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(in.Out, "d2d", "lib")); err == nil {
		t.Error("windows bundle has d2d/lib; the DLLs belong next to d2d.exe")
	}
	b, _ := os.ReadFile(in.Out + "/SOURCE.txt")
	if !strings.Contains(string(b), "d2d/d2d.exe (the game engine)") {
		t.Errorf("SOURCE.txt does not name the .exe:\n%s", b)
	}
	in2 := fake(t)
	in2.OS = "macos"
	if err := Assemble(in2); err == nil || !strings.Contains(err.Error(), "--os") {
		t.Errorf("unknown os accepted: %v", err)
	}
}

func TestWriteZip(t *testing.T) {
	in := fake(t)
	in.OS = "windows"
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	a, b := filepath.Join(d, "a.zip"), filepath.Join(d, "b.zip")
	if err := WriteZip(in.Out, "didle-0.1.0", a); err != nil {
		t.Fatal(err)
	}
	// times on disk must not reach the archive
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(in.Out, "VERSION"), later, later); err != nil {
		t.Fatal(err)
	}
	if err := WriteZip(in.Out, "didle-0.1.0", b); err != nil {
		t.Fatal(err)
	}
	ba, _ := os.ReadFile(a)
	bb, _ := os.ReadFile(b)
	if !bytes.Equal(ba, bb) {
		t.Fatal("two zips of the same folder differ")
	}
	zr, err := zip.OpenReader(a)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	var names []string
	for _, f := range zr.File {
		names = append(names, strings.TrimSuffix(f.Name, "/"))
		if !strings.HasPrefix(f.Name, "didle-0.1.0/") || strings.Contains(f.Name, `\`) {
			t.Errorf("bad entry name %q", f.Name)
		}
		if !f.Modified.Equal(zipEpoch) {
			t.Errorf("%s time %v", f.Name, f.Modified)
		}
		if f.Name == "didle-0.1.0/d2d/d2d.exe" {
			rc, _ := f.Open()
			got, _ := io.ReadAll(rc)
			rc.Close()
			if string(got) != "engine" {
				t.Errorf("d2d.exe content %q", got)
			}
		}
	}
	if !sort.StringsAreSorted(names) || len(names) < 8 {
		t.Errorf("entries not sorted or too few: %v", names)
	}
}

func TestRunFlagsZipWindows(t *testing.T) {
	in := fake(t)
	var out, errb bytes.Buffer
	z := filepath.Join(t.TempDir(), "x.zip")
	args := []string{"--os", "windows", "--out", in.Out, "--version", in.Version, "--didle", in.Didle, "--d2bot", in.D2Bot, "--d2dview", in.D2DView,
		"--d2d", in.D2D, "--licenses", in.Licenses, "--overlay", in.Overlay, "--d2d-repo", in.D2DRepo, "--d2d-commit", in.D2DCommit,
		"--bot-repo", in.BotRepo, "--bot-commit", in.BotCommit, "--zip", z}
	if c := run(args, &out, &errb); c != 0 {
		t.Fatalf("exit %d: %s", c, errb.String())
	}
	zr, err := zip.OpenReader(z)
	if err != nil {
		t.Fatal(err)
	}
	zr.Close()
}
