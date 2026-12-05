package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Helpers that keep the unit tests runnable on Windows (card wintests). The tests describe Unix and macOS layouts
// with slash paths; on a Windows host the code under test builds them with filepath, so the expected text is
// converted the same way. Real Windows behaviour is covered by e2e_windows_test.go.

// pj converts a slash path of an expectation to the host's separators.
func pj(p string) string { return filepath.FromSlash(p) }

// readRepoFile reads a file of the source checkout (a path relative to this package). A test binary that runs away
// from the checkout (a cross-built .exe copied to another PC) skips instead of failing.
func readRepoFile(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(rel))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skipf("not run from a source checkout (%s is absent)", rel)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// skipOnWindows skips a test whose subject only exists on Unix hosts (mode bits, ps output, shell fixtures).
func skipOnWindows(t *testing.T, why string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip(why)
	}
}

// shortRunBase is a folder for the control socket: the launcher refuses socket paths over maxSockPath, and the deep
// folders of t.TempDir (test name, counter) on a Windows temp folder go over it.
func shortRunBase(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return t.TempDir()
	}
	d, err := os.MkdirTemp("", "r")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}
