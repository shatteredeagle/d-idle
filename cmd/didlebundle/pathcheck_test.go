package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestCheckBundlePath(t *testing.T) {
	fsys := fstest.MapFS{
		"didle.exe":                            {Data: []byte("x")},
		"d2d/SDL3.dll":                         {Data: []byte("x")},
		"licenses/" + strings.Repeat("a", 300): {Data: []byte("x")},
	}
	if err := CheckBundlePath(fsys, `C:\didle`, "windows"); err != nil {
		t.Fatalf("short path refused: %v", err)
	}
	atLimit := `C:\` + strings.Repeat("d", MaxBundlePath-len(`C:\`)-1-len(`d2d/SDL3.dll`))
	if err := CheckBundlePath(fsys, atLimit, "windows"); err != nil {
		t.Fatalf("exactly at the limit refused: %v", err)
	}
	err := CheckBundlePath(fsys, atLimit+"d", "windows")
	if err == nil || !strings.Contains(err.Error(), "too long") || !strings.Contains(err.Error(), "SDL3.dll") {
		t.Fatalf("over the limit accepted or unclear: %v", err)
	}
	if err := CheckBundlePath(fsys, atLimit+"d", "linux"); err != nil {
		t.Fatalf("linux must not care: %v", err)
	}
}
