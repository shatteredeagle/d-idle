package bot

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Knobs retired by the ledger review of 2026-11-28 (card ledexec): a tuning.json that still names one loads and
// changes nothing, and the key is no longer a knob.
func TestRetiredLedgerKnobsKeyLoads(t *testing.T) {
	for _, key := range []string{"bot.mercReviveUnverified", "invdesk.verbs", "invdesk.instant", "watch.paletteFeed", "loot.vault"} {
		nt := env.DefaultTuning()
		want := nt
		if err := ApplyOverrides(&nt, map[string]float64{key: 1}); err != nil || nt != want {
			t.Fatalf("%s: retired key must load and change nothing: %v", key, err)
		}
		for _, k := range env.Knobs() {
			if k.Key == key {
				t.Fatalf("%s is still a knob", key)
			}
		}
	}
}
