package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
)

// Set at build time by didlepack's recipe: -ldflags "-X main.bundleVersion=0.1.0 -X main.botCommit=<40 hex>".
// A plain `go build` gives "dev" and the commit Go stamped into the binary (empty outside a git checkout).
var (
	bundleVersion = "dev"
	botCommit     = ""
)

// VersionLine is what --version prints and what --dry-run --json carries.
func VersionLine() string {
	c := botCommit
	if c == "" {
		c = vcsRevision()
	}
	if c == "" {
		c = "unknown"
	}
	return fmt.Sprintf("didle %s (bot commit %s)", bundleVersion, c)
}

func vcsRevision() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}
	return ""
}

// recordDataVersion writes <data>/VERSION once, so an update can see which bundle created the data. Informational
// only: nothing reads it back, and an existing file (the first bundle's) is never overwritten.
func recordDataVersion(dataDir string) error {
	f := filepath.Join(dataDir, "VERSION")
	if _, err := os.Lstat(f); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(f, []byte(VersionLine()+"\n"), 0o600)
}
