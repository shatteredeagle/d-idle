package main

import (
	"strings"
	"testing"
	"testing/fstest"
	"unsafe"
)

// The Windows branches run here on Linux because the OS is a parameter (platform.go); the syscalls themselves are in
// build-tagged files that GOOS=windows go vet checks and a real Windows box has to drill (docs/standalone-windows.md).

func winBundle() fstest.MapFS {
	f := func() *fstest.MapFile { return &fstest.MapFile{Data: []byte("x"), Mode: 0o644} } // no execute bit on purpose
	return fstest.MapFS{
		"bin/d2bot.exe": f(), "bin/d2dview.exe": f(), "d2d/d2d.exe": f(),
		"licenses/GPL-3.0.txt": f(), "SOURCE.txt": f(),
	}
}

func TestFindLayoutWindows(t *testing.T) {
	l, err := FindLayoutOS(winBundle(), `C:\didle`, "windows")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{l.Bot, l.Tap, l.Daemon} {
		if !strings.HasSuffix(p, ".exe") {
			t.Errorf("%s has no .exe", p)
		}
	}
	// the Linux names are not enough on Windows, and the missing file is named with its suffix
	if _, err := FindLayoutOS(goodBundle(), "/b", "windows"); err == nil || !strings.Contains(err.Error(), "d2bot.exe is missing") {
		t.Errorf("linux bundle accepted as windows: %v", err)
	}
	// and the other way round
	if _, err := FindLayoutOS(winBundle(), "/b", "linux"); err == nil || !strings.Contains(err.Error(), "bin/d2bot is missing") {
		t.Errorf("windows bundle accepted as linux: %v", err)
	}
}

func TestPlatformHelpers(t *testing.T) {
	if exeSuffix("windows") != ".exe" || exeSuffix("linux") != "" || exeSuffix("darwin") != "" {
		t.Error("exeSuffix")
	}
	if libPathVar("windows") != "PATH" || libPathVar("linux") != "LD_LIBRARY_PATH" {
		t.Error("libPathVar")
	}
	if !envKeyEqual("windows", "Path", "PATH") || envKeyEqual("linux", "Path", "PATH") {
		t.Error("envKeyEqual")
	}
	name, args := browserCmd("windows", "http://127.0.0.1:8891/watch?t=a&b=c")
	if name != "rundll32" || len(args) != 2 || args[1] != "http://127.0.0.1:8891/watch?t=a&b=c" {
		t.Errorf("windows browser: %s %v", name, args)
	}
	if n, _ := browserCmd("darwin", "u"); n != "open" {
		t.Error("darwin browser")
	}
	if n, _ := browserCmd("linux", "u"); n != "xdg-open" {
		t.Error("linux browser")
	}
}

func TestAclArgs(t *testing.T) {
	got := strings.Join(aclArgs(`C:\d\watch.token`, `PC\me`, false), " ")
	if got != `C:\d\watch.token /inheritance:r /grant:r PC\me:F` {
		t.Errorf("file: %s", got)
	}
	if got := aclArgs(`C:\d`, `PC\me`, true)[3]; got != `PC\me:(OI)(CI)F` {
		t.Errorf("dir: %s", got)
	}
	env := map[string]string{"USERNAME": "me", "USERDOMAIN": "PC"}
	if u := currentUser(func(k string) string { return env[k] }); u != `PC\me` {
		t.Errorf("user %q", u)
	}
	if u := currentUser(func(string) string { return "" }); u != "" {
		t.Errorf("unknown user %q", u)
	}
}

func TestRunDirWithoutUID(t *testing.T) {
	none := func(string) string { return "" }
	a := RunDir(none, `C:\Temp`, -1, `C:\data\a`) // os.Getuid() is -1 on Windows
	if strings.Contains(a, "didle--1") || !strings.Contains(a, "didle-") {
		t.Errorf("run dir %q", a)
	}
	if a == RunDir(none, `C:\Temp`, -1, `C:\data\b`) {
		t.Error("two data roots share a run dir")
	}
}

// The Job Object struct must have the Windows x64 size or SetInformationJobObject fails (S: 144 bytes in winnt.h).
func TestJobObjectLayout(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("layout is pinned for 64-bit targets")
	}
	if jobExtendedLimitSize != 144 {
		t.Errorf("JOBOBJECT_EXTENDED_LIMIT_INFORMATION is %d bytes, want 144", jobExtendedLimitSize)
	}
	var j jobExtendedLimit
	if off := unsafe.Offsetof(j.LimitFlags); off != 16 {
		t.Errorf("LimitFlags at %d, want 16", off)
	}
	if off := unsafe.Offsetof(j.IoInfo); off != 64 { // after the 64-byte JOBOBJECT_BASIC_LIMIT_INFORMATION
		t.Errorf("IoInfo at %d, want 64", off)
	}
}
