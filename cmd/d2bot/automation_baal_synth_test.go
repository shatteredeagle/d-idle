package main

// SYNTHETIC SAVE, mechanics only, not a real Baal kill (owner decision 2026-12-10). Gate G7 evidence:
// docs/probes/baal-unlock-synthetic-2026-12-10.md. The .d2s files below are written by hand (no game, no memory writes);
// they run through the real scanSaves -> saves.ProgressFile -> quest.SaveSource -> Gate.ObserveAs -> Ledger path.

import (
	"encoding/binary"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/saves"
)

// synthD2S builds a minimal valid v96 save (same layout as internal/saves build()). class: 1 Sorceress, 3 Paladin.
// done lists the difficulties whose Eve of Destruction word (quest table word 40) is set to Done (0x8001).
func synthD2S(name string, class byte, hardcore bool, done ...int) []byte {
	h := make([]byte, 0x2FD)
	binary.LittleEndian.PutUint32(h[0:], d2s.Signature)
	binary.LittleEndian.PutUint32(h[4:], d2s.Version)
	copy(h[0x14:], name)
	h[0x24] = d2s.FlagExpansion
	if hardcore {
		h[0x24] |= d2s.FlagHardcore
	}
	h[0x28] = class
	h[0x2B] = 1
	h[0xA8] = 0x80
	copy(h[0x14F:], "Woo!")
	copy(h[0x279:], "WS")
	copy(h[0x2CA:], "w4")
	for _, d := range done {
		binary.LittleEndian.PutUint16(h[0x14F+10+d*96+40*2:], 0x8001)
	}
	b := append(h, 'g', 'f', 0xFF, 0x01)
	b = append(b, 'i', 'f')
	b = append(b, make([]byte, 30)...)
	b = append(b, 'J', 'M', 0, 0)
	binary.LittleEndian.PutUint32(b[8:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[0xC:], d2s.Checksum(b))
	return b
}

func TestSyntheticBaalUnlock(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "save")
	if err := os.Mkdir(save, 0o755); err != nil {
		t.Fatal(err)
	}
	put := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(save, name+".d2s"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("SynSorcN", synthD2S("SynSorcN", 1, false, 0))    // Sorceress, Baal dead on Normal only
	put("SynPalNM", synthD2S("SynPalNM", 3, false, 0, 1)) // Paladin, Normal and Nightmare
	put("SynHcPal", synthD2S("SynHcPal", 3, true, 0))     // hardcore Paladin, Normal
	put("SynCtrl", synthD2S("SynCtrl", 1, false))         // control: no Baal kill

	// The decoded save must show the words, or the test would prove nothing.
	p, err := saves.ProgressFile(filepath.Join(save, "SynPalNM.d2s"))
	if err != nil || !p.Difficulty[0].Quest("eve_of_destruction").Done || !p.Difficulty[1].Quest("eve_of_destruction").Done || p.Difficulty[2].Quest("eve_of_destruction").Done {
		t.Fatalf("synthetic save does not decode as built: %v %+v", err, p.Difficulty[1].Quest("eve_of_destruction"))
	}
	if b, _ := quest.BaalDead(quest.NewReader(quest.SaveSource{P: p}), 1); !b.Dead || b.Evidence != quest.EvSave {
		t.Fatalf("BaalDead nightmare: %+v", b)
	}

	g := gateAt(t, dir, "SynSorcN", nil)
	scanSaves(g, save, time.Unix(1e9, 0), slog.Default())

	ledPath := filepath.Join(dir, automation.LedgerFile)
	ents, err := (&automation.Ledger{Path: ledPath}).Entries()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]automation.Entry{}
	for _, e := range ents {
		got[e.Hero+" "+e.Feat] = e
	}
	want := []struct {
		hero, feat string
		hc         bool
	}{
		{"SynSorcN", "boss_killed:baal:0", false},
		{"SynPalNM", "boss_killed:baal:0", false},
		{"SynPalNM", "boss_killed:baal:1", false},
		{"SynHcPal", "boss_killed:baal:0", true},
	}
	if len(ents) != len(want) {
		t.Fatalf("ledger has %d lines, want %d: %+v", len(ents), len(want), ents)
	}
	for _, w := range want {
		e, ok := got[w.hero+" "+w.feat]
		if !ok || e.Hardcore != w.hc {
			t.Errorf("ledger line %s %s hardcore=%v missing or wrong: %+v", w.hero, w.feat, w.hc, e)
		}
	}
	for _, e := range ents {
		if e.Hero == "SynCtrl" {
			t.Errorf("control hero without a kill was recorded: %+v", e)
		}
	}

	// Counters. Normal: sorc 1 + softcore pal 1 + hardcore pal 2 = 4; Nightmare: 1.
	cat, _ := automation.Shipped()
	nf := automation.Feat{Kind: "boss_killed", Boss: "baal", Difficulty: 0}
	nmf := automation.Feat{Kind: "boss_killed", Boss: "baal", Difficulty: 1}
	if n := len(automation.Heroes(ents, nf)); n != 3 {
		t.Errorf("normal heroes = %d, want 3", n)
	}
	if n := automation.Points(ents, nf, cat.HardcoreWeight); cat.HardcoreWeight != 2 || n != 4 {
		t.Errorf("normal points = %d (weight %d), want 4 (2)", n, cat.HardcoreWeight)
	}
	if n := automation.Points(ents, nmf, cat.HardcoreWeight); n != 1 {
		t.Errorf("nightmare points = %d, want 1", n)
	}

	// No double count on re-read.
	before, _ := os.ReadFile(ledPath)
	scanSaves(g, save, time.Unix(2e9, 0), slog.Default())
	if after, _ := os.ReadFile(ledPath); string(after) != string(before) {
		t.Errorf("re-scan changed the ledger:\n%s\n---\n%s", before, after)
	}

	// Unlock state per hero (same ledger, a gate per hero).
	state := func(hero string) map[string]automation.Status {
		m := map[string]automation.Status{}
		for _, s := range gateAt(t, dir, hero, nil).Statuses() {
			m[s.ID] = s
		}
		return m
	}
	check := func(hero string, equip, quests, tidy bool, scope string) {
		t.Helper()
		s := state(hero)
		if s["auto_equip"].Unlocked != equip || s["auto_quests"].Unlocked != quests || s["auto_vault_tidy"].Unlocked != tidy {
			t.Errorf("%s: unlocked equip=%v quests=%v tidy=%v, want %v %v %v", hero, s["auto_equip"].Unlocked, s["auto_quests"].Unlocked, s["auto_vault_tidy"].Unlocked, equip, quests, tidy)
		}
		if scope != "" && s["auto_quests"].Scope != scope {
			t.Errorf("%s: quests scope %q, want %q", hero, s["auto_quests"].Scope, scope)
		}
	}
	check("SynSorcN", false, true, true, "hero") // Normal kill: quests and tidy by hero; equip needs Nightmare or the account
	check("SynPalNM", true, true, true, "hero")  // Nightmare kill adds equip
	check("SynHcPal", false, true, true, "hero")
	// The control hero has no kill of its own, so only the account scope (4 Normal points >= 3) unlocks it.
	check("SynCtrl", false, true, true, "account")
	// Account: Normal has 4 points (>= 3), Nightmare 1 (< 3): any hero gets quests and tidy; equip stays locked until 3 points.
	check("Newbie", false, true, true, "account")
	if s := state("Newbie")["auto_equip"]; s.Have != 1 || s.Need != 3 {
		t.Errorf("equip progress for a new hero: have %d need %d, want 1 of 3", s.Have, s.Need)
	}
	// Knobs follow the unlock.
	if k := gateAt(t, dir, "Newbie", nil).Knobs(); k["quests.autoAll"] != 1 || k["loot.vaultTidyAuto"] != 1 || k["resource.gearDecisions"] != 0 {
		t.Errorf("Newbie knobs %v", k)
	}
	if k := gateAt(t, dir, "SynPalNM", nil).Knobs(); k["resource.gearDecisions"] != 1 || k["leveler.gearScore"] != 1 {
		t.Errorf("SynPalNM knobs %v", k)
	}
}
