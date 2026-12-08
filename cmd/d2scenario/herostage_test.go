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

// gainTables is the stand-in tables with the class's per-level mana gain (charstats quarter points: Paladin 6,
// Sorceress 8 in the 1.14d table).
type gainTables struct {
	hero.Tables
	q, l map[string]int
}

func (g gainTables) ManaPerLevel(class string) (int, bool) { q, ok := g.q[class]; return q, ok }
func (g gainTables) LifePerLevel(class string) (int, bool) { q, ok := g.l[class]; return q, ok }

// The raw level write grants no per-level mana (V clips: 15 at clvl 14 to 20); the prep adds (level-1) x ManaPerLevel to
// the maximum it reads back, ledgered, and fills the mana to it. Two classes; a row with no gain data leaves it alone.
func TestPrepGrantsTheManaOfTheLevel(t *testing.T) {
	scs, err := loadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		class string
		want  int // 25 plus (13 x quarter / 4)
		life  int // 45 plus the life gain
	}{{"Paladin", 25 + 19, 45 + 26}, {"Sorceress", 25 + 26, 45 + 13}} {
		s, err := findScenario(scs, "loadout.paladin-example-clone")
		if err != nil {
			t.Fatal(err)
		}
		s.Pre.FromSave, s.Pre.Level, s.Pre.FullLife = "", 14, true
		s.Pre.HeroProfile = scenario.HeroPlayed
		s.Matrix.Classes = []string{c.class}
		su, err := scenario.BuildSetup(s, c.class, 11)
		if err != nil {
			t.Fatal(err)
		}
		g, err := startSmokeGame(c.class)
		if err != nil {
			t.Fatal(err)
		}
		cl := d2dctl.New(g.Path(), d2dctl.Options{})
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		work := t.TempDir()
		ledger := filepath.Join(work, "l.jsonl")
		err = grantLevelMana(ctx, cl, s, c.class, gainTables{hero.NameTables(), map[string]int{"Paladin": 6, "Sorceress": 8}, map[string]int{"Paladin": 8, "Sorceress": 4}}, ledger)
		sv, _, serr := cl.State(ctx)
		none := grantLevelMana(ctx, cl, s, c.class, hero.NameTables(), ledger)
		cl.Close()
		cancel()
		g.Close()
		_ = su
		if err != nil || serr != nil || none != nil {
			t.Fatalf("%s: %v %v %v", c.class, err, serr, none)
		}
		if sv.Mana.Max != c.want {
			t.Errorf("%s clvl 14: max mana %d, want %d", c.class, sv.Mana.Max, c.want)
		}
		if sv.Life.Max != c.life {
			t.Errorf("%s clvl 14: max life %d, want %d", c.class, sv.Life.Max, c.life)
		}
		if b, _ := os.ReadFile(ledger); strings.Count(string(b), "debug stat 9") != 1 || strings.Count(string(b), "debug stat 8") != 1 || strings.Count(string(b), "debug stat 7") != 1 || strings.Count(string(b), "debug stat 6") != 1 {
			t.Errorf("%s: want one ledgered mana write, ledger %s", c.class, b)
		}
	}
}

// The requested life percentage is the LAST setup write (V nest-fight rows 2026-12-05: 35 requested, 73 to 75 read, because the
// cut came before the points, the gear and the second full-life fill). Two classes; the read back is checked too.
func TestLifePctSurvivesTheLaterFills(t *testing.T) {
	scs, err := loadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"Paladin", "Sorceress"} {
		s, err := findScenario(scs, "loadout.paladin-example-clone")
		if err != nil {
			t.Fatal(err)
		}
		s.Pre.FromSave, s.Pre.Level, s.Pre.FullLife, s.Pre.LifePct = "", 14, true, 35
		s.Pre.HeroProfile = scenario.HeroPlayed
		s.Matrix.Classes = []string{class}
		su, err := scenario.BuildSetup(s, class, 11)
		if err != nil {
			t.Fatal(err)
		}
		if su.LifePct != 35 {
			t.Fatalf("%s: setup life pct %d", class, su.LifePct)
		}
		g, err := startSmokeGame(class)
		if err != nil {
			t.Fatal(err)
		}
		c := d2dctl.New(g.Path(), d2dctl.Options{})
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		work := t.TempDir()
		_, why := prepHero(ctx, c, s, scenario.Run{ID: s.ID, Class: class, Seed: 11}, su, gainTables{hero.NameTables(), map[string]int{"Paladin": 6, "Sorceress": 8}, map[string]int{"Paladin": 8, "Sorceress": 4}},
			prepPaths{ledger: filepath.Join(work, "l.jsonl"), data: work, state: work, hero: "Doofer"})
		sv, _, serr := c.State(ctx)
		c.Close()
		cancel()
		g.Close()
		if serr != nil {
			t.Fatal(serr)
		}
		if strings.Contains(why, "life percentage") {
			t.Errorf("%s: %q", class, why)
		}
		if got := sv.Life.Cur * 100 / sv.Life.Max; got < 31 || got > 39 {
			t.Errorf("%s: hero starts at %d%% life (%d of %d), want 35", class, got, sv.Life.Cur, sv.Life.Max)
		}
	}
}
