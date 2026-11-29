package env

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The historical set must not shrink: dropping a key would make an old tuning.json naming it fail to load.
func TestRetiredHistoricalSetUnchanged(t *testing.T) {
	want := strings.Fields(`bot.starveGold bot.starveRecoverGold merc.reviveReserveMax bot.farmReset bot.tickLogSec
bot.mercReviveUnverified invdesk.verbs invdesk.instant watch.paletteFeed loot.vault bot.zoneModel bot.mercReviveLoopN
bot.mercReviveLoopMin bot.cubeJobs bot.cubeMaxJobs agency.planner bot.cubeRuneCap bot.cubeGemCap bot.admission
bot.arbiterShadow combat.minionRead input.planner nav.warpRead ui.managementFast input.hotkeyMap nav.fullGrid
quests.layoutRead`)
	for _, k := range want {
		if !RetiredKnobs[k] {
			t.Errorf("%s dropped from RetiredKnobs", k)
		}
	}
}

func TestRetireRegisters(t *testing.T) {
	const k = "test.retireProbe"
	retire(k)
	defer delete(RetiredKnobs, k)
	if !RetiredKnobs[k] {
		t.Fatal("retire did not register")
	}
}

// A ledger row closed as retired or default-on names a knob that is gone: its key must still load.
func TestLedgerRetiredKeysRegistered(t *testing.T) {
	files, _ := filepath.Glob("../../data/darklaunch/*.json")
	if len(files) == 0 {
		t.Skip("no ledger rows")
	}
	live := map[string]bool{}
	for _, k := range Knobs() {
		live[k.Key] = true
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var row struct{ Name, Status string }
		if err := json.Unmarshal(b, &row); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if row.Status != "retired" && row.Status != "default-on" {
			continue
		}
		if !live[row.Name] && !RetiredKnobs[row.Name] {
			t.Errorf("%s: status %s, knob gone, not in RetiredKnobs (add internal/env/retired_*.go)", row.Name, row.Status)
		}
	}
}
