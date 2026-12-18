package env

import "testing"

// Live pair 2026-12-18 (card gcdefault): 200 cuts GC CPU by about a fifth against Go's 100.
func TestGCPercentDefaultIs200(t *testing.T) {
	for _, k := range botKnobs() {
		if k.Key == "bot.gcPercent" {
			if k.Default != 200 {
				t.Fatalf("bot.gcPercent default %v, want 200", k.Default)
			}
			return
		}
	}
	t.Fatal("bot.gcPercent knob missing")
}
