package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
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

func vcsRevision() string { return vcsSetting("vcs.revision") }

func vcsSetting(key string) string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}

// stampVars are the DIDLE_BUNDLE_* variables the window process reads for its About page. Only values that exist
// are set: version is bundleVersion (-X, "dev" for a plain build), commit is botCommit or Go's vcs.revision, date is
// Go's vcs.time (RFC 3339; there is no separate build-date variable, so a -X build outside a git checkout has none).
// Nothing is exported as "unknown".
func stampVars() []string {
	c := botCommit
	if c == "" {
		c = vcsRevision()
	}
	var out []string
	for _, kv := range [][2]string{{"DIDLE_BUNDLE_VERSION", bundleVersion}, {"DIDLE_BUNDLE_COMMIT", c}, {"DIDLE_BUNDLE_DATE", vcsSetting("vcs.time")}} {
		if kv[1] != "" {
			out = append(out, kv[0]+"="+kv[1])
		}
	}
	return out
}

// withStamp returns env without any DIDLE_BUNDLE_VERSION/COMMIT/DATE entry, followed by vars.
func withStamp(env, vars []string) []string {
	out := make([]string, 0, len(env)+len(vars))
	for _, e := range env {
		if strings.HasPrefix(e, "DIDLE_BUNDLE_VERSION=") || strings.HasPrefix(e, "DIDLE_BUNDLE_COMMIT=") || strings.HasPrefix(e, "DIDLE_BUNDLE_DATE=") {
			continue
		}
		out = append(out, e)
	}
	return append(out, vars...)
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
