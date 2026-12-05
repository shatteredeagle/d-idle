package didleupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestDarwinExtractKeepsSignatureAndRuns runs only on macOS (card releasepath). The Go linker ad hoc signs every
// darwin/arm64 binary, so the test binary itself is a signed Mach-O: pack it the way didlepack does, extract it with the
// real extractor, and check that the code signature still verifies, that the file runs, and that no quarantine
// attribute is carried over from the (quarantined) archive. This is the macOS half of the update path that no fixture
// exercises: an update never goes through a browser, so Gatekeeper's quarantine check does not apply to it (S: Apple
// documents quarantine as set by the downloading application; Go's net/http sets nothing).
func TestDarwinExtractKeepsSignatureAndRuns(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "bin/", Typeflag: tar.TypeDir, Mode: 0o755})
	tw.WriteHeader(&tar.Header{Name: "bin/d2bot", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(self))})
	tw.Write(self)
	tw.Close()
	zw.Close()
	arch := filepath.Join(t.TempDir(), "a.tar.gz")
	if err := os.WriteFile(arch, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	// what a browser would add to the archive; extraction must not copy it to the program files
	if out, err := exec.Command("xattr", "-w", "com.apple.quarantine", "0081;00000000;Test;", arch).CombinedOutput(); err != nil {
		t.Logf("cannot set a quarantine attribute here (%v: %s); continuing without it", err, out)
	}
	dst := filepath.Join(t.TempDir(), "out")
	f, err := os.Open(arch)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := ExtractTarGz(f, dst, DefaultLimits); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dst, "bin", "d2bot")
	if out, err := exec.Command("codesign", "--verify", "--strict", exe).CombinedOutput(); err != nil {
		t.Fatalf("signature broken by extraction: %v\n%s", err, out)
	}
	if out, err := exec.Command("xattr", "-l", exe).CombinedOutput(); err != nil || strings.Contains(string(out), "quarantine") {
		t.Fatalf("extracted program carries attributes: %v %q", err, out)
	}
	if out, err := exec.Command(exe, "-test.run=^$").CombinedOutput(); err != nil {
		t.Fatalf("extracted program does not run: %v\n%s", err, out)
	}
}
