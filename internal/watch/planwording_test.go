package watch

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The wording of the Plan page (held points, the respec price with the gold balance, the handoff line) wraps on a phone: the elements
// that carry it are plain hint paragraphs, and no rule makes a hint one line or hides its end (cards uiloot, uiplanpage).
func TestPlanWordingWrapsOnAPhone(t *testing.T) {
	for _, id := range []string{"heldtext", "plangold", "attrnote"} {
		if !regexp.MustCompile(`<p class="d-hint" id="` + id + `"`).MatchString(pointsPage) {
			t.Errorf("#%s is not a plain d-hint paragraph", id)
		}
	}
	css, _ := os.ReadFile("web/components.css")
	for _, rule := range regexp.MustCompile(`\.d-hint[^{]*\{[^}]*\}`).FindAllString(string(css), -1) {
		for _, bad := range []string{"white-space: nowrap", "text-overflow", "overflow: hidden"} {
			if strings.Contains(rule, bad) {
				t.Errorf(".d-hint carries %q: the plan wording would be cut on a phone: %s", bad, rule)
			}
		}
	}
	js, _ := os.ReadFile("web/points.js")
	for _, want := range []string{"Waiting on you", "Held points", "Changing it later is a respec"} {
		if !strings.Contains(string(js), want) {
			t.Errorf("points.js lost the wording %q", want)
		}
	}
	// ADR 0034: "waiting for you" never shows while Auto-spend is on, and the page asks no question
	if strings.Contains(string(js), "waiting for you") {
		t.Error("points.js writes \"waiting for you\": the held section is \"Held points\" while Auto-spend is on")
	}
}
