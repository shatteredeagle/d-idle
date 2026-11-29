package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/scenario/hero"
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

// A from_save hero is whatever the save holds: a loaded clvl-20 hero passes the prep (no declared level to check),
// while the same game under the same row without from_save is still refused on the level row. Two classes.
func TestPrepSkipsSelfCheckForFromSave(t *testing.T) {
	scs, err := loadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	clone, err := findScenario(scs, "loadout.paladin-example-clone")
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"Paladin", "Sorceress"} {
		for _, fromSave := range []bool{true, false} {
			s := clone
			s.Matrix.Classes = []string{class}
			if !fromSave {
				s.Pre.FromSave = ""
			}
			r := scenario.Run{ID: s.ID, Class: class, Seed: 11}
			su, err := scenario.BuildSetup(s, class, 11)
			if err != nil {
				t.Fatal(err)
			}
			g, err := startSmokeGame(class)
			if err != nil {
				t.Fatal(err)
			}
			g.level = 20
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			c := d2dctl.New(g.Path(), d2dctl.Options{})
			work := t.TempDir()
			_, why := prepHero(ctx, c, s, r, su, hero.NameTables(), prepPaths{ledger: filepath.Join(work, "l.jsonl"), data: work, state: work, hero: "Doofer"})
			c.Close()
			cancel()
			g.Close()
			if fromSave && why != "" {
				t.Errorf("%s from_save: blocked %q", class, why)
			}
			if !fromSave && !strings.Contains(why, "selfcheck: level") {
				t.Errorf("%s without from_save: %q, want the level row to fail", class, why)
			}
		}
	}
}
