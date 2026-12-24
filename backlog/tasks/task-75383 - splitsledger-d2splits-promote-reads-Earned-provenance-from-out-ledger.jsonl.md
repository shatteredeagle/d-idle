---
id: TASK-75383
title: 'splitsledger: d2splits promote reads Earned provenance from out/ledger.jsonl'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T15:06:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69228000
card: "splitsledger"
no_milestone: "small tool fix"
branch: agent/splitsledger
lane: next
verify: live
verified: offline
result: "merged, not verified live: promote -ledger reads run_label Earned and writes_after_start 0 from out/ledger.jsonl; promote -stopped-ledger is the separate, differently labelled path for stopped (VOID) door snapshots; offline tests only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab promotes QD6112 with -stopped-ledger and its door run loads the snapshot"
owns:
  - "internal/splits/snap/promote.go"
  - "internal/splits/snap/promote_test.go"
  - "cmd/d2splits/main.go"
exclusive: []
contracts: []
evidence: "go test -p 1 ./cmd/d2splits ./internal/splits/...; merge 290befdb81 of agent/splitsledger on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Arms stopped by read rules or ending without results.json cannot be promoted. The ledger path uses the same criteria (run_label Earned, writes_after_start 0), only the source of the label moves.

Second, separate path `-stopped-ledger out/ledger.jsonl [-cheats FILE]` for a run STOPPED before a measured event (a door snapshot: ledger line VOID, run_label Unverified, no writes_after_start key). Accepted only when: ledger setup EARNED and setup_tags only EARNED, verdict VOID, not dirty with a recorded bot_commit, the snapshot manifest label EARNED, and `<run>.cheats.jsonl` (default beside the ledger or one folder up) holds exactly one runstart line and nothing after it (before it only markers). The corpus entry is labelled "lab-played, earned to the door, run not judged" with the note "mechanics evidence for the door bench, never gate evidence" (set.json source plus run_setup_tags STOPPED-NOT-JUDGED); `snap.EarnedSource` refuses such a set for any gate or earned reader. The strict -ledger and -results paths are unchanged and still refuse the stopped line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 promote -ledger accepts an Earned zero-write arm and refuses CHEATED, write-after-start, unlabelled, dirty and missing ledger
- [x] #2 results.json path unchanged
- [x] #3 promote -stopped-ledger accepts a VOID run with only runstart in cheats; refuses a write after runstart, CHEATED tag, dirty tree, missing cheats file, two runstart lines; strict paths still refuse it; EarnedSource rejects the set
- [ ] #4 Live check: lane-lab promotes QD6112 with -stopped-ledger and its door run loads the snapshot (live check)
<!-- AC:END -->
