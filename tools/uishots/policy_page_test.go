package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/watch"
)

// policyDeny are the strings the audit (docs/research/ui-audit-2026-12-07.md finding 5) calls jargon: build words, file paths and
// internal ids must not reach the Policy page.
var policyDeny = []string{"partly wired", "not wired", "(U)", "docs/", ".md", "user decision", "pickit", "t1.", "risk dial", "today's rule", "Knobs", "knob", "tally", "Tally"}

func policyFixture(t *testing.T, class string) *httptest.Server {
	t.Helper()
	cat, err := decide.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	tbl, err := decide.ShippedPolicy(cat)
	if err != nil {
		t.Fatal(err)
	}
	st, err := decide.New(cat, "fixture", &decide.ManualClock{})
	if err != nil {
		t.Fatal(err)
	}
	ps, err := watch.NewPolicySheet(st, cat, tbl, func() string { return class }, func() float64 { return 30 }, watch.NewAwayLog(nil), func(map[string]*float64) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	m := http.NewServeMux()
	for _, p := range watch.PolicyRoutes {
		m.Handle(p, ps.PolicyHandler())
	}
	return httptest.NewServer(m)
}

func get(t *testing.T, url string) string {
	t.Helper()
	r, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, e := r.Body.Read(buf)
		b.Write(buf[:n])
		if e != nil {
			break
		}
	}
	return b.String()
}

// The Policy page shows no jargon, every control is at least 44 px high (the one control class is styled in policy.css), and
// both builds get the same short page.
func TestPolicyPagePlainAndTouchSized(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		srv := policyFixture(t, class)
		page := get(t, srv.URL+"/watch/policy")
		css := get(t, srv.URL+"/watch/policy.css")
		js := get(t, srv.URL+"/watch/policy.js")
		srv.Close()
		text := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(page, " ")
		for _, d := range policyDeny {
			if strings.Contains(text, d) || strings.Contains(js, "'"+d) {
				t.Errorf("%s: the page shows %q", class, d)
			}
		}
		if n := strings.Count(page, "<section"); n != 8 {
			t.Errorf("%s: %d cards, want the plan card and seven rows: %.200s", class, n, page)
		}
		for _, b := range regexp.MustCompile(`<button[^>]*class="([^"]*)"`).FindAllStringSubmatch(page, -1) {
			if !strings.Contains(b[1], "pbtn") {
				t.Errorf("%s: button class %q is not the 44 px class", class, b[1])
			}
		}
		if m := regexp.MustCompile(`\.pbtn\{min-height:(\d+)px`).FindStringSubmatch(css); m == nil || atoiOr(m[1]) < 44 {
			t.Errorf("%s: .pbtn is under 44 px: %v", class, m)
		}
	}
}

func atoiOr(s string) int { n, _ := strconv.Atoi(s); return n }
