package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMenubarHelperPathIsRecordedOnce(t *testing.T) {
	dir := t.TempDir()
	if menubarHelper(dir) != "" {
		t.Fatal("a helper that is not there")
	}
	h := filepath.Join(dir, menubarName)
	if err := os.WriteFile(h, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := menubarHelper(dir); got != h {
		t.Fatalf("helper %q", got)
	}
	sup := filepath.Join(t.TempDir(), "d.idle")
	for i := 0; i < 2; i++ {
		if err := recordMenubar(sup, h); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(sup, "menubar-path"))
	if string(b) != h+"\n" {
		t.Errorf("menubar-path %q", b)
	}
}
