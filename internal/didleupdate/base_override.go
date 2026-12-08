package didleupdate

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Dev-only drill override (design docs/design/update-path-2026-12-08.md, D5). It only moves WHERE the release
// list and the assets are fetched from, so a drill never has to publish a visible release. It adds no trust:
// Check still verifies the manifest signature against the embedded keys before believing a field, binds the
// manifest to its tag, and the caller still applies Admit. Ignored unless EnvDev is "1".
const (
	EnvUpdateBase = "DIDLE_UPDATE_BASE" // API base, e.g. https://drill.example/ (replaces https://api.github.com)
	EnvDev        = "DIDLE_DEV"         // "1" arms development-only switches
)

// ApplyBase points c at the DIDLE_UPDATE_BASE location when DIDLE_DEV=1 and the variable is set. It returns the
// base in force ("" when the override is off or ignored). The override base must be https (plain http only for a
// loopback address, for local drills) and the allow-list shrinks to exactly its host: the GitHub hosts are not
// reachable while it is in force. A malformed value is an error, never a silent fall back to GitHub.
func ApplyBase(c *Client, getenv func(string) string) (string, error) {
	raw := strings.TrimSpace(getenv(EnvUpdateBase))
	if raw == "" || getenv(EnvDev) != "1" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return "", fmt.Errorf("%s: %q is not a usable base URL", EnvUpdateBase, raw)
	}
	loop := false
	if ip := net.ParseIP(u.Hostname()); ip != nil {
		loop = ip.IsLoopback()
	} else {
		loop = u.Hostname() == "localhost"
	}
	switch {
	case u.Scheme == "https":
	case u.Scheme == "http" && loop:
		c.AllowInsecure = true
	default:
		return "", fmt.Errorf("%s: only https (or http on a loopback address) is accepted, got %q", EnvUpdateBase, u.Scheme)
	}
	host := u.Hostname()
	c.BaseURL = strings.TrimRight(raw, "/")
	c.AllowHost = func(h string) bool { return h == host }
	return c.BaseURL, nil
}
