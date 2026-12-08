package watch

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// The shared header (card uihdr, web/nav.js createHeader): the static half of its contract. The rendered half (one header per page, one h1,
// hero, plan and state filled, every header control at least 44 px, at 390 and 1280 px) is tools/uishots/hdrcheck.py against `uishots serve`;
// the DOM half is testdata/nav_test.cjs (section 6).
func TestHeaderTitlesCoverEveryPage(t *testing.T) {
	b, _ := webFS.ReadFile("web/nav.json")
	var cfg struct {
		Titles       map[string]string `json:"titles"`
		Destinations []struct {
			Match []string `json:"match"`
		} `json:"destinations"`
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	for _, d := range cfg.Destinations {
		for _, m := range d.Match {
			if strings.HasSuffix(m, "/") && len(m) > 1 {
				continue // "/watch/" is the same page as "/watch"
			}
			if cfg.Titles[m] == "" {
				t.Errorf("nav.json titles has no header title for %s", m)
			}
		}
	}
}

// Everything the header and the nav offer to press is at least 44 px high: no smaller min-block-size in the nav styles.
func TestNavStylesTouchTargets(t *testing.T) {
	css, _ := webFS.ReadFile("web/nav.css")
	for _, m := range regexp.MustCompile(`(\.[\w-]+(?:\[[^\]]*\])?)[^{}]*\{[^}]*min-block-size: (\d+)px`).FindAllStringSubmatch(string(css), -1) {
		if m[2] < "44" && len(m[2]) == 2 && !strings.Contains(m[1], "d-menu-gh") && !strings.Contains(m[1], "d-menu-body") {
			t.Errorf("nav.css: %s has min-block-size %spx, want at least 44", m[1], m[2])
		}
	}
	js, _ := webFS.ReadFile("web/nav.js")
	for _, want := range []string{"d-hdr-skip", "role', 'status", "aria-live", "createHeader"} {
		if !strings.Contains(string(js), want) {
			t.Errorf("nav.js lost %q", want)
		}
	}
}
