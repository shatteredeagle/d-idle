package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/cheat"
)

func TestRunLedgerSetupBeforeMarkerAndCount(t *testing.T) {
	dir := t.TempDir()
	setup := filepath.Join(dir, "setup-ledger.jsonl")
	var b strings.Builder
	for _, l := range []ledgerLine{{Time: "2026-11-29T03:00:00Z", Verb: "debug stat 12 10", Reason: "SETUP: clvl 10"}, {Time: "bad", Verb: "debug give hp1 pack", Reason: "SETUP: potion", Reply: "ok"}} {
		j, _ := json.Marshal(l)
		b.Write(append(j, '\n'))
	}
	b.WriteString("not json\n")
	j, _ := json.Marshal(ledgerLine{Time: "2026-11-29T03:00:01Z", Verb: "selfcheck", Reason: "READ-ONLY hero self-check"})
	b.Write(append(j, '\n'))
	if err := os.WriteFile(setup, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 29, 3, 5, 0, 0, time.UTC)
	path := filepath.Join(dir, "run.cheats.jsonl")
	l, err := startRunLedger(path, setup, "r1", "pg-x", "Hero", now)
	if err != nil {
		t.Fatal(err)
	}
	es, _ := l.List(cheat.Filter{})
	if len(es) != 3 || es[0].Kind != "d2d-debug" || es[1].Params["verb"] != "debug give hp1 pack" || es[2].Kind != cheat.KindRunStart {
		t.Fatalf("entries %+v", es)
	}
	if n, err := endRunLedger(l, "r1", "pg-x", "Hero", 0, now); err != nil || n != 0 {
		t.Fatalf("clean run: %d %v", n, err)
	}
	// a refusal is the bot trying: counted by the Proving Ground, recorded as a failed entry (not a write for d2cheat)
	if n, err := endRunLedger(l, "r1", "pg-x", "Hero", 2, now); err != nil || n != 2 {
		t.Fatalf("refused: %d %v", n, err)
	}
	if n, _, _ := l.WritesAfterStart("r1"); n != 0 {
		t.Fatalf("d2cheat count of refusals: %d", n)
	}
	// a successful write after the marker counts in both
	if err := l.Append(cheat.Entry{Time: now, Actor: "x", Instance: "pg-x", Kind: cheat.KindGold, Reason: "after", Success: true}); err != nil {
		t.Fatal(err)
	}
	if n, err := endRunLedger(l, "r1", "pg-x", "Hero", 0, now); err != nil || n != 1 {
		t.Fatalf("one write after the start: %d %v", n, err)
	}
	if !strings.Contains(runLedgerLine(path, "r1", 1, 0), "d2cheat --ledger "+path+" ledger --since-run r1") {
		t.Fatal("trace line does not name the check")
	}
}

func TestRunLedgerNoSetupAndUnknownRun(t *testing.T) {
	dir := t.TempDir()
	l, err := startRunLedger(filepath.Join(dir, "c.jsonl"), filepath.Join(dir, "missing.jsonl"), "r2", "pg-y", "Hero", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if n, err := endRunLedger(l, "r2", "pg-y", "Hero", 0, time.Now()); err != nil || n != 0 {
		t.Fatalf("fresh hero: %d %v", n, err)
	}
	if _, err := endRunLedger(l, "other", "pg-y", "Hero", 0, time.Now()); err == nil {
		t.Fatal("no marker read as a count")
	}
}
