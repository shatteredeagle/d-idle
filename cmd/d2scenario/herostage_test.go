package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/scenario"
)

// A staged hero set must land where the d2d of that home reads saves: XDG_CONFIG_HOME/d2d/save, with XDG_CONFIG_HOME
// the Process ConfigDir the runner gives the d2d (home/config). The first staging went to XDG_DATA_HOME and the d2d
// found no hero (card paladinlate). Two classes, the set's file names copied unchanged.
func TestHeroSetStagesIntoTheD2dSaveFolder(t *testing.T) {
	for _, c := range []struct{ class, hero string }{{"Paladin", "Doofer"}, {"Sorceress", "Sorci"}} {
		corpus, home := t.TempDir(), t.TempDir()
		entry := filepath.Join(corpus, "k1")
		if err := os.MkdirAll(entry, 0o755); err != nil {
			t.Fatal(err)
		}
		body := []byte("stand-in bytes, not a save")
		if err := os.WriteFile(filepath.Join(entry, c.hero+".d2s"), body, 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		set := scenario.HeroSet{Version: scenario.HeroSetVersion, Key: "k1", Class: c.class, Hero: c.hero, Provenance: scenario.ProvPlayedClone,
			Files: []scenario.HeroSetFile{{Name: c.hero + ".d2s", SHA256: hex.EncodeToString(sum[:])}}}
		b, _ := json.Marshal(set)
		if err := os.WriteFile(filepath.Join(entry, "set.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := scenario.StageHeroSet(corpus, "k1", d2dSaveDir(home)); err != nil {
			t.Fatal(err)
		}
		p := d2dinput.Process{ConfigDir: filepath.Join(home, "config")} // what execOne starts the d2d with
		want := filepath.Join(p.ConfigDir, "d2d", "save", c.hero+".d2s")
		if got, err := os.ReadFile(want); err != nil || string(got) != string(body) {
			t.Fatalf("%s: staged save not at %s (%v)", c.class, want, err)
		}
	}
}
