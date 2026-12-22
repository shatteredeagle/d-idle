---
id: TASK-75363
title: 'jnllean: lean command journal mode for scenario runs (pure-read verbs skipped)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:01:00Z'
updated_date: '2026-12-22T23:15:00Z'
labels:
  - d2d
  - feature
  - lane-core
dependencies: []
priority: medium
ordinal: 69222000
card: "jnllean"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/jnllean
lane: next
verify: live
verified: U
result: "merged, not verified live: D2DCTL_JOURNAL_MODE=lean (opt-in; D2DCTL_JOURNAL_FULL=1 forces full) skips an explicit pure-read list, header mode=lean, JournalMode/CheckComparable helpers; the d2scenario/d2ddet wiring and docs are the lab card"
evidence: "go vet + go test -p 1 ./internal/d2dctl; GOOS=windows go vet ./internal/d2dctl; TestJournalLeanMode, TestLeanKeepsEveryWriteVerb, TestCheckComparable"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a Paladin scenario run in lean mode: journalWrites equals the full-mode count and d2ddet compare refuses a lean against a full journal"
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable lab review E (fable-review-fblab-2026-12-18.md, proposed card C, finding 4): 88 percent of journal records are pure reads no judge uses. Core half only; the lab half (cmd/d2scenario run.go, fieldledger.go) is a second card after this one. Determinism-sensitive: the commands-only pair must stay identical.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D2DCTL_JOURNAL_MODE=lean skips only the verbs on an explicit pure-read list and writes mode=lean in the journal header; an unknown verb is always recorded
- [x] #2 Checkpoints unchanged; journalWrites gives the same count on a full journal and on its lean form for three recorded journals (Sorceress and Paladin)
- [x] #3 determinism-run and the -journal flag force full mode; a compare of a lean against a full journal is refused with a message (card half for cmd/d2scenario and docs/d2d-determinism.md goes to a lab card)
- [ ] #4 Live check: a Paladin scenario run in lean mode: journalWrites equals the full-mode count and d2ddet compare refuses a lean against a full journal (live check)
<!-- AC:END -->
