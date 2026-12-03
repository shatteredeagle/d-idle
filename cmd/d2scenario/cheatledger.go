package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"d2lod-bot/internal/cheat"
)

// The run's cheat ledger (card demo-harness, TASK-1221). The Proving Ground counted "writes after start" only as the
// gated verbs the bot's d2d refused; nothing a d2cheat reader could check. Each town-start run now also writes a
// cheat ledger at an explicit path next to its trace: every SETUP verb of the prep (setup-ledger.jsonl) as a d2d-debug
// entry, then the run-start marker, then one failed entry per refused write. `d2cheat --ledger <path> ledger
// --since-run <run>` reads it. The explicit path matters: d2dslot.sh points XDG_DATA_HOME into the slot, so a default
// ledger path lands in the slot directory, which the next run deletes (finding of itemgen-g6, 2026-11-28).

const runLedgerActor = "d2scenario"

// startRunLedger writes the SETUP entries and the marker of run. A setup ledger that does not exist means no setup verb.
func startRunLedger(path, setupLedger, run, inst, hero string, now time.Time) (*cheat.Ledger, error) {
	l := cheat.NewLedger(path)
	if f, err := os.Open(setupLedger); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
		for sc.Scan() {
			var s ledgerLine
			if json.Unmarshal(sc.Bytes(), &s) != nil || s.Verb == "" || strings.HasPrefix(s.Reason, "READ-ONLY") {
				continue // the self-check is a read (validate.go), not a write
			}
			at, err := time.Parse(time.RFC3339, s.Time)
			if err != nil {
				at = now
			}
			e := cheat.Entry{Time: at.UTC(), Actor: runLedgerActor, Instance: inst, Character: hero, Kind: "d2d-debug",
				Params: map[string]any{"verb": s.Verb}, Reason: s.Reason, Success: true}
			if s.Reply != "" {
				e.After = map[string]any{"reply": s.Reply}
			}
			if err := l.Append(e); err != nil {
				f.Close()
				return nil, err
			}
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return l, l.MarkRun(run, runLedgerActor, inst, "scenario bot start: SETUP above, nothing may write after this line", now)
}

// recordAccepted appends one successful entry per mutating command the bot's d2d accepted after the start (from its command
// journal): the d2cheat count of the run then includes them. A town start runs on a d2d without lab verbs, so a refusal was
// the only thing counted before (review 2026-12-03 F1); an accepted `item create`, direct equip or payment slipped through.
func recordAccepted(l *cheat.Ledger, run, inst, hero string, verbs []string, now time.Time) error {
	for _, v := range verbs {
		if err := l.Append(cheat.Entry{Time: now.UTC(), Actor: runLedgerActor, Instance: inst, Character: hero, Kind: "d2d-debug",
			Params: map[string]any{"verb": v}, Reason: "a write the bot's d2d accepted after the start (command journal)", Success: true, Run: run}); err != nil {
			return err
		}
	}
	return nil
}

// endRunLedger records the refused attempts (failed entries: a refused verb changed nothing) and returns the run's
// writes after start: the refusals (the bot tried; the Proving Ground's CRUTCH line counts them) plus every successful
// entry after the marker.
func endRunLedger(l *cheat.Ledger, run, inst, hero string, refused int, now time.Time) (int, error) {
	for range max(refused, 0) {
		if err := l.Append(cheat.Entry{Time: now.UTC(), Actor: runLedgerActor, Instance: inst, Character: hero, Kind: "d2d-debug",
			Reason: "a gated verb after the start, refused by the bot's d2d (no lab verbs)", Error: "err lab verbs off", Run: run}); err != nil {
			return -1, err
		}
	}
	n, _, err := l.WritesAfterStart(run)
	if err != nil {
		return -1, err
	}
	return max(refused, 0) + n, nil
}

// runLedgerLine is the trace line that names the count and how to check it.
func runLedgerLine(path, run string, writes, refused int) string {
	return fmt.Sprintf("d2scenario: writes after start: %d (refused %d; check: d2cheat --ledger %s ledger --since-run %s)", writes, refused, path, run)
}
