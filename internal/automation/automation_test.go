package automation

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/quest"
)

func baalWords(norm, nm bool) quest.Reader {
	ms := &quest.MapSource{Ev: quest.EvSave}
	w := func(done bool) uint16 {
		if done {
			return 0x8001
		}
		return 0
	}
	ms.Set(0, quest.BaalQuest, w(norm))
	ms.Set(1, quest.BaalQuest, w(nm))
	return quest.NewReader(ms)
}

func gateFor(t *testing.T, hero string, dev bool) (*Gate, *Ledger) {
	t.Helper()
	cat, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	led := &Ledger{Path: filepath.Join(dir, LedgerFile)}
	env := func(string) string { return "" }
	if dev {
		env = func(k string) string {
			if k == DevEnv {
				return "1"
			}
			return ""
		}
	}
	return NewGate(cat, led, func() string { return hero }, filepath.Join(dir, "automation.json"), env), led
}

func active(g *Gate) map[string]bool {
	m := map[string]bool{}
	for _, s := range g.Statuses() {
		m[s.ID] = s.Active
	}
	return m
}

func TestLockedByDefault(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	if a := active(g); a["auto_equip"] || a["auto_quests"] || g.Knobs() != nil {
		t.Fatalf("a fresh hero has automations on: %v %v", a, g.Knobs())
	}
	for _, s := range g.Statuses() {
		if s.Need != 3 || s.Have != 0 || s.UnlockText == "" {
			t.Errorf("progress wrong: %+v", s)
		}
	}
}

func TestHeroUnlockByQuestRecord(t *testing.T) {
	g, led := gateFor(t, "Anna", false)
	// Andariel dead on Normal only (ADR 0040, owner 2026-12-27): quests unlock, equip does not.
	added, err := g.Observe(andarielWord(0x0002, 0), false, time.Unix(1e9, 0))
	if err != nil || len(added) != 1 {
		t.Fatalf("observe: %v %v", added, err)
	}
	if a := active(g); !a["auto_quests"] || a["auto_equip"] || a["auto_vault_tidy"] {
		t.Fatalf("hero unlock: %v", a)
	}
	if k := g.Knobs(); k["quests.autoAll"] != 1 || k["resource.gearDecisions"] != 0 {
		t.Errorf("knobs %v", k)
	}
	if _, err := g.Observe(baalWords(true, true), false, time.Unix(1e9, 0)); err != nil {
		t.Fatal(err)
	}
	if a := active(g); !a["auto_equip"] {
		t.Fatalf("nightmare Baal unlocks auto-equip: %v", a)
	}
	// Observed twice: one line per hero and feat.
	if added, _ := g.Observe(baalWords(true, true), false, time.Unix(1e9, 0)); len(added) != 0 {
		t.Errorf("duplicate written: %v", added)
	}
	if es, _ := led.Entries(); len(es) != 3 { // Andariel Normal, Baal Normal, Baal Nightmare
		t.Errorf("ledger %v", es)
	}
	// Another hero of the account is not unlocked by it.
	g2 := NewGate(g.Cat, led, func() string { return "Bea" }, "", nil)
	if a := active(g2); a["auto_equip"] || a["auto_quests"] {
		t.Errorf("one hero's feat unlocked another: %v", a)
	}
}

func TestProxyEvidenceDoesNotCount(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	ms := &quest.MapSource{Ev: quest.EvProxy}
	ms.Set(0, quest.BaalQuest, 0x8001)
	if added, _ := g.Observe(quest.NewReader(ms), false, time.Now()); len(added) != 0 {
		t.Errorf("a proxy counted: %v", added)
	}
}

func TestAccountUnlockAndDeletedHeroes(t *testing.T) {
	g, led := gateFor(t, "Newbie", false)
	for _, h := range []string{"H1", "H2"} {
		for _, f := range g.Cat.Feats() {
			led.Record(h, f, false, time.Now())
		}
	}
	if a := active(g); a["auto_equip"] {
		t.Fatalf("2 of 3 heroes must not unlock: %v", a)
	}
	for _, s := range g.Statuses() {
		if s.Have != 2 {
			t.Errorf("progress %+v", s)
		}
	}
	// A hardcore hero counts like any other; heroes that no longer exist stay in the ledger (the ledger never shrinks).
	for _, f := range g.Cat.Feats() {
		led.Record("H3", f, true, time.Now())
	}
	for _, s := range g.Statuses() {
		if !s.Unlocked || s.Scope != ScopeAccount {
			t.Errorf("3 heroes unlock the account from clvl 1: %+v", s)
		}
	}
	if k := g.Knobs(); k["resource.gearDecisions"] != 1 || k["quests.autoAll"] != 1 {
		t.Errorf("knobs %v", k)
	}
}

// The vault tidy row (card vaulttab): locked by default, a per-hero switch once unlocked, laid knob loot.vaultTidyAuto, dev unlocks it.
func TestVaultTidyRow(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	a, ok := g.Cat.Find("auto_vault_tidy")
	if !ok || a.Knobs["loot.vaultTidyAuto"] != 1 || a.Note == "" || a.UnlockText == "" {
		t.Fatalf("row %+v %v", a, ok)
	}
	if active(g)["auto_vault_tidy"] || g.Knobs()["loot.vaultTidyAuto"] != 0 {
		t.Fatal("locked by default")
	}
	if ok, _ := g.SetSwitch("auto_vault_tidy", false); ok {
		t.Fatal("a locked automation has no switch")
	}
	g.Observe(baalWords(true, false), false, time.Now()) // the placeholder rung: Baal on Normal
	if !active(g)["auto_vault_tidy"] || g.Knobs()["loot.vaultTidyAuto"] != 1 {
		t.Fatalf("unlocked: %v %v", active(g), g.Knobs())
	}
	if ok, err := g.SetSwitch("auto_vault_tidy", false); !ok || err != nil || active(g)["auto_vault_tidy"] || g.Knobs()["loot.vaultTidyAuto"] != 0 {
		t.Fatalf("per-hero switch: %v %v %v", ok, err, g.Knobs())
	}
	d, _ := gateFor(t, "Bea", true)
	if !active(d)["auto_vault_tidy"] {
		t.Fatal("DIDLE_DEV unlocks it")
	}
}

func TestSwitchOffAndOn(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	if ok, _ := g.SetSwitch("auto_equip", false); ok {
		t.Fatal("a locked automation has no switch")
	}
	ms := &quest.MapSource{Ev: quest.EvSave}
	ms.Set(0, quest.BaalQuest, 0x8001)
	ms.Set(1, quest.BaalQuest, 0x8001)
	ms.Set(0, quest.AndarielQuest, 0x0002)
	g.Observe(quest.NewReader(ms), false, time.Now())
	if s := g.Signature(); s != "auto_equip,auto_quests,auto_vault_tidy,auto_merc," {
		t.Fatalf("signature %q", s)
	}
	if ok, err := g.SetSwitch("auto_equip", false); !ok || err != nil {
		t.Fatalf("switch: %v %v", ok, err)
	}
	if a := active(g); a["auto_equip"] || !a["auto_quests"] {
		t.Errorf("after off: %v", a)
	}
	if k := g.Knobs(); k["resource.gearDecisions"] != 0 || k["quests.autoAll"] != 1 {
		t.Errorf("knobs after off: %v", k)
	}
	g.SetSwitch("auto_equip", true)
	if a := active(g); !a["auto_equip"] {
		t.Errorf("after on: %v", a)
	}
	if ok, _ := g.SetSwitch("nope", true); ok {
		t.Error("unknown id accepted")
	}
}

func TestDevOverrideLeavesLedgerAlone(t *testing.T) {
	g, led := gateFor(t, "Anna", true)
	if a := active(g); !a["auto_equip"] || !a["auto_quests"] {
		t.Fatalf("dev: %v", a)
	}
	if _, err := os.Stat(led.Path); err == nil {
		t.Error("dev mode wrote the ledger")
	}
}

func TestCatalogFailsClosed(t *testing.T) {
	for name, body := range map[string]string{
		"empty":    `{"schema":"unlock.automations/1","account_heroes":3,"automations":[]}`,
		"no knobs": `{"schema":"unlock.automations/1","account_heroes":3,"automations":[{"id":"a","title":"A","unlock_text":"u","feat":{"kind":"boss_killed","boss":"baal","difficulty":0}}]}`,
		"n zero":   `{"schema":"unlock.automations/1","account_heroes":0,"automations":[{"id":"a","title":"A","unlock_text":"u","feat":{"kind":"boss_killed","boss":"baal","difficulty":0},"knobs":{"x":1}}]}`,
		"unknown":  `{"schema":"unlock.automations/1","account_heroes":3,"extra":1,"automations":[]}`,
	} {
		if _, err := Parse([]byte(body)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestHardcoreCountsDouble(t *testing.T) {
	cases := []struct {
		name  string
		heros map[string]bool // hero -> hardcore
		raw   string          // extra ledger lines without a mode field
		have  int
		acct  bool
	}{
		{"softcore only needs 3", map[string]bool{"A": false, "B": false}, "", 2, false},
		{"three softcore", map[string]bool{"A": false, "B": false, "C": false}, "", 3, true},
		{"one hardcore one softcore", map[string]bool{"A": true, "B": false}, "", 3, true},
		{"two hardcore", map[string]bool{"A": true, "B": true}, "", 4, true},
		{"one hardcore alone", map[string]bool{"A": true}, "", 2, false},
		{"missing mode field is softcore", map[string]bool{"A": true}, `{"hero":"Old","feat":"%s","at":"2026-12-01T00:00:00Z"}` + "\n", 3, true},
	}
	for _, c := range cases {
		g, led := gateFor(t, "Newbie", false)
		f := g.Cat.Feats()[0]
		for h, hc := range c.heros {
			led.Record(h, f, hc, time.Now())
		}
		if c.raw != "" {
			fh, _ := os.OpenFile(led.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			fmt.Fprintf(fh, c.raw, f.Key())
			fh.Close()
		}
		for _, a := range g.Cat.Automations {
			if a.Feat.Key() != f.Key() {
				continue
			}
			for _, s := range g.Statuses() {
				if s.ID != a.ID {
					continue
				}
				if s.Have != c.have || (s.Scope == ScopeAccount) != c.acct {
					t.Errorf("%s: %+v want have %d account %v", c.name, s, c.have, c.acct)
				}
			}
		}
	}
	cat, _ := Parse([]byte(`{"schema":"unlock.automations/1","account_heroes":3,"automations":[{"id":"x","title":"x","unlock_text":"x","feat":{"kind":"boss_killed","boss":"baal","difficulty":0},"knobs":{"a":1}}]}`))
	if cat.HardcoreWeight != 2 {
		t.Errorf("default weight %d", cat.HardcoreWeight)
	}
}
