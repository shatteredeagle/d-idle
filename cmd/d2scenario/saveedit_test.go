package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/scenario"
)

func tinySave(class byte, name string) []byte {
	h := make([]byte, 0x2FD)
	copy(h, []byte{0x55, 0xAA, 0x55, 0xAA})
	binary.LittleEndian.PutUint32(h[4:], 96)
	copy(h[0x14:], name)
	h[0x28], h[0x2B], h[0xA8] = class, 60, 0x80
	copy(h[0x14F:], "Woo!")
	copy(h[0x279:], "WS")
	copy(h[0x2CA:], "w4")
	b := append(h, 'g', 'f', 0xFF, 0x01, 'i', 'f')
	b = append(b, make([]byte, 30)...)
	b = append(b, 'J', 'M', 0, 0)
	binary.LittleEndian.PutUint32(b[8:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[0xC:], d2s.Checksum(b))
	return b
}

// The runner edits <hero>.d2s in the save folder and ledgers one line per write with the setup reason; a missing file is an
// error that is ledgered too.
func TestApplySaveEditFile(t *testing.T) {
	five := 5
	for _, class := range []byte{1, 3} {
		dir := t.TempDir()
		ledger := filepath.Join(dir, "ledger.jsonl")
		if err := os.WriteFile(filepath.Join(dir, "Faith.d2s"), tinySave(class, "Faith"), 0o644); err != nil {
			t.Fatal(err)
		}
		su := scenario.Setup{SaveEditReason: "SETUP: scenario x", SaveEdit: &scenario.SaveEdit{Progression: &five, Difficulty: "nightmare", Act: 4,
			Quests: []scenario.SaveQuest{{Difficulty: "nightmare", Record: 40, Word: 0x2001}}}}
		if err := applySaveEditFile(dir, "Faith", su, ledger); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(dir, "Faith.d2s"))
		f, err := d2s.Parse(b)
		if err != nil {
			t.Fatal(err)
		}
		if w, _ := f.QuestWord(1, 40); w != 0x2001 || f.Progression() != 5 || f.Difficulty(1) != 0x84 || f.Difficulty(0) != 0 || f.Class() != int(class) {
			t.Errorf("class %d: word %#x progression %d diff bytes %#x %#x", class, w, f.Progression(), f.Difficulty(0), f.Difficulty(1))
		}
		if _, err := os.Stat(filepath.Join(dir, "Faith.d2s.saveedit.tmp")); err == nil {
			t.Error("temp file left behind")
		}
		lg, _ := os.ReadFile(ledger)
		if n := bytes.Count(lg, []byte("\n")); n != 3 || !strings.Contains(string(lg), "SETUP: scenario x") || !strings.Contains(string(lg), "quest nightmare record 40 = 0x2001") {
			t.Errorf("ledger (%d lines): %s", n, lg)
		}
	}
	dir := t.TempDir()
	ledger := filepath.Join(dir, "ledger.jsonl")
	su := scenario.Setup{SaveEditReason: "r", SaveEdit: &scenario.SaveEdit{Progression: &five}}
	if err := applySaveEditFile(dir, "Nobody", su, ledger); err == nil {
		t.Error("missing save: want an error")
	}
	if lg, _ := os.ReadFile(ledger); !strings.Contains(string(lg), "FAILED") {
		t.Errorf("failure not ledgered: %s", lg)
	}
	if err := applySaveEditFile(dir, "Nobody", scenario.Setup{}, ledger); err != nil {
		t.Errorf("no edit declared: %v", err)
	}
}
