package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestRealPatchDownload fetches the real LODPatch_114d.exe from the vendor's server and checks it against the pinned
// hash. It never runs by default (network, 6 MB); set D2_REAL_PATCH_DOWNLOAD=1, with the user's standing go for ONE
// test download (2026-11-30). Built with `go test -c` for Windows it is how the download was checked on a real PC.
func TestRealPatchDownload(t *testing.T) {
	if os.Getenv("D2_REAL_PATCH_DOWNLOAD") != "1" {
		t.Skip("set D2_REAL_PATCH_DOWNLOAD=1 for the one real download")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dir := t.TempDir()
	got, err := DownloadPatch(ctx, &http.Client{}, DefaultPatchSource, dir)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(got)
	if err != nil || filepath.Dir(got) != dir {
		t.Fatalf("kept file %q: %v", got, err)
	}
	t.Logf("downloaded %s, %d bytes, hash checked by DownloadPatch", filepath.Base(got), fi.Size())
}
