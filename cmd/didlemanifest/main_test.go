package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/didleupdate"
)

func TestBuildAndSummary(t *testing.T) {
	d := t.TempDir()
	lin := filepath.Join(d, "didle-0.2.0-linux-x86_64.tar.gz")
	win := filepath.Join(d, "didle-0.2.0-windows-x86_64.zip")
	os.WriteFile(lin, []byte("lin"), 0o644)
	os.WriteFile(win, []byte("windows!"), 0o644)
	out := filepath.Join(d, "MANIFEST.json")
	args := []string{"build", "-version", "0.2.0", "-seq", "5", "-min-from", "0.1.0", "-data-schema", "1",
		"-bot", "didle-v0.2.0", "-d2d", "didle-v0.2.0", "-issued", "2026-12-01T10:00:00Z", "-revoke", "0.1.0",
		"-asset", "windows/x86_64=" + win + ",100", "-asset", "linux/x86_64=" + lin + ",90", "-out", out}
	if err := run(args, os.Stdout); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	m, err := didleupdate.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := m.PickAsset("windows", "x86_64")
	if err != nil || a.Size != 8 || a.UnpackedSize != 100 || len(a.SHA256) != 64 {
		t.Fatalf("asset %+v %v", a, err)
	}
	var sb bytes.Buffer
	if err := run([]string{"summary", "-in", out}, &sb); err != nil || !strings.Contains(sb.String(), "didle 0.2.0 (seq 5") {
		t.Fatalf("summary %q %v", sb.String(), err)
	}
	// Same inputs, same bytes.
	out2 := filepath.Join(d, "M2.json")
	args[len(args)-1] = out2
	if err := run(args, os.Stdout); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(out2)
	if !bytes.Equal(b, b2) {
		t.Fatal("build not reproducible")
	}
	if err := run([]string{"build", "-version", "x"}, os.Stdout); err == nil {
		t.Fatal("invalid build accepted")
	}
	if err := run([]string{"build", "-asset", "bad"}, os.Stdout); err == nil {
		t.Fatal("bad asset spec accepted")
	}
}
