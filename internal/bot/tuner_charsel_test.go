package bot

import (
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/charsel"
	"d2lod-bot/internal/env"
)

// The per-character tuning.json is parked under characters/<name>/state and swapped in as state/tuning.json
// (charsel.SwapState); the tuner must layer it over the preset like the instance file.
func TestTunerCharacterFileLayersOverPreset(t *testing.T) {
	inst := t.TempDir()
	parked := filepath.Join(inst, "characters", "Doofer", "state")
	if err := os.MkdirAll(parked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parked, "tuning.json"), []byte(`{"version":1,"data":{"overrides":{"bot.farmResetPct":70}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := charsel.SwapState(inst, "", "Doofer"); err != nil {
		t.Fatal(err)
	}
	preset := Config{Tuning: map[string]float64{"loot.vaultRevealGold": 1, "loot.vaultKeep": 1}}
	var tune env.Tuning
	if _, err := NewTuner(&tune, preset, filepath.Join(inst, "state", "tuning.json")); err != nil {
		t.Fatal(err)
	}
	if tune.Loot.VaultRevealGold != 1 || tune.Loot.VaultKeep != 1 || tune.Bot.FarmResetPct != 70 {
		t.Fatalf("character file replaced the preset: %+v %+v", tune.Loot, tune.Bot.FarmResetPct)
	}
}
