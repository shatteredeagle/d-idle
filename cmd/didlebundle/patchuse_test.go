package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestPatchVerified(t *testing.T) {
	d := t.TempDir()
	body := []byte("installer bytes")
	sum := sha256.Sum256(body)
	src := PatchSource{SHA256: hex.EncodeToString(sum[:])}
	if PatchVerified(d, src) {
		t.Fatal("no file counted")
	}
	os.MkdirAll(PatchDir(d), 0o755)
	os.WriteFile(PatchPath(d), []byte("something else"), 0o644)
	if PatchVerified(d, src) {
		t.Fatal("a wrong file counted")
	}
	os.WriteFile(PatchPath(d), body, 0o644)
	if !PatchVerified(d, src) {
		t.Fatal("the pinned file did not count")
	}
	if PatchVerified(d, PatchSource{}) {
		t.Fatal("no pinned hash must never verify")
	}
}
