package didleupdate

import (
	"fmt"
	"strings"
)

// The bundle's VERSION file: line 1 is the bare semver (the swap compares it with the manifest version, design
// section 7 step 4), then informational "d2d-commit" and "bot-commit" lines. didlepack writes it with
// VersionFileText; every reader goes through ParseVersionFile.

// VersionFileText is the content didlepack writes.
func VersionFileText(version, d2dCommit, botCommit string) string {
	return fmt.Sprintf("%s\nd2d-commit %s\nbot-commit %s\n", version, d2dCommit, botCommit)
}

// ParseVersionFile returns the version in a VERSION file's first line, "" when it is empty. It also accepts the
// first line "bundle X.Y.Z" that the published 0.1.2 bundles carry (written before the contract was fixed).
func ParseVersionFile(b []byte) string {
	first, _, _ := strings.Cut(string(b), "\n")
	first = strings.TrimSpace(first)
	if rest, ok := strings.CutPrefix(first, "bundle "); ok {
		first = strings.TrimSpace(rest)
	}
	return first
}
