package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCmpVer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"GLIBC_2.43", "GLIBC_2.9", 1}, {"GLIBC_2.38", "GLIBC_2.38", 0}, {"GLIBC_2.4", "GLIBC_2.35", -1}, {"GLIBC_2.2", "", 1}, {"", "", 0},
	} {
		if got := cmpVer(c.a, c.b); got != c.want {
			t.Errorf("cmpVer(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLibReportMessage(t *testing.T) {
	r := LibReport{Missing: []string{"libcurl.so.4", "libfoo.so.1"}, NeedGlibc: "GLIBC_2.43", HaveGlibc: "GLIBC_2.39"}
	if r.OK() {
		t.Fatal("report with missing libraries is OK")
	}
	m := r.Message()
	for _, want := range []string{"libcurl.so.4 (package libcurl4", "libfoo.so.1", "glibc 2.43", "has 2.39"} {
		if !strings.Contains(m, want) {
			t.Errorf("message lacks %q: %s", want, m)
		}
	}
	if m := (LibReport{Missing: []string{"libsndio.so.7"}}).Message(); !strings.Contains(m, "libsndio7.0") {
		t.Errorf("no hint for libsndio.so.7: %s", m)
	}
	if !(LibReport{NeedGlibc: "GLIBC_2.35", HaveGlibc: "GLIBC_2.39"}).OK() || !(LibReport{NeedGlibc: "GLIBC_2.35"}).OK() {
		t.Error("new enough or unknown glibc must be OK")
	}
}

// A non-ELF stand-in (what the launcher tests use as d2d) is skipped, not an error.
func TestCheckLibsNotELF(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "d2d")
	os.WriteFile(f, []byte("#!/bin/sh\n"), 0o755)
	if r := CheckLibs(f, filepath.Join(d, "lib"), "", nil); !r.OK() || r.NeedGlibc != "" {
		t.Fatalf("%+v", r)
	}
}

// A real dynamic ELF of this machine: /bin/sh needs libc, which the system folders hold; with no search folders at
// all every NEEDED library is missing.
func TestCheckLibsRealELF(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux only")
	}
	sh, err := filepath.EvalSymlinks("/bin/sh")
	if err != nil {
		t.Skip("no /bin/sh")
	}
	if r := CheckLibs(sh, t.TempDir(), "", systemDirs()); len(r.Missing) > 0 {
		t.Skipf("unusual layout, missing %v", r.Missing)
	} else if r.NeedGlibc == "" || r.HaveGlibc == "" {
		t.Errorf("glibc versions not read: %+v", r)
	}
	if r := CheckLibs(sh, t.TempDir(), "", nil); len(r.Missing) == 0 {
		t.Error("nothing reported missing with no search folders")
	}
}
