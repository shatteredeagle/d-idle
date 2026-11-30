package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// The reveal fixture page names its stage, mounts the real modules and ships no game art.
func TestRevealFixturePage(t *testing.T) {
	for _, st := range []string{"freeze", "hang", "card", "fly"} {
		w := httptest.NewRecorder()
		revealPage(w, httptest.NewRequest("GET", "/__reveal?stage="+st+"&reduced=1&miss=0", nil))
		b := w.Body.String()
		if w.Code != 200 || !strings.Contains(b, `stage = "`+st+`"`) || !strings.Contains(b, "/watch/panels/video/reveal.js") ||
			!strings.Contains(b, "reduced = true") || !strings.Contains(b, "miss = undefined") || !strings.Contains(b, "no game art") {
			t.Fatalf("%s: %d %.200s", st, w.Code, b)
		}
	}
	w := httptest.NewRecorder()
	revealPage(w, httptest.NewRequest("GET", "/__reveal?stage=nope", nil))
	if w.Code != 400 {
		t.Fatalf("unknown stage: %d", w.Code)
	}
}
