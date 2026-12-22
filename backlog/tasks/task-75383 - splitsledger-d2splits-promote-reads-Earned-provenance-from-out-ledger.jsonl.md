---
id: TASK-75383
title: 'splitsledger: d2splits promote reads Earned provenance from out/ledger.jsonl'
status: Proposed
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
result: "merged, not verified live: promote -ledger reads run_label Earned and writes_after_start 0 from out/ledger.jsonl; offline tests only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab promotes QD6112 with -ledger and its door run loads the snapshot"
owns:
  - "internal/splits/snap/promote.go"
  - "internal/splits/snap/promote_test.go"
  - "cmd/d2splits/main.go"
exclusive: []
contracts: []
evidence: go test -p 1 ./cmd/d2splits ./internal/splits/...
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Arms stopped by read rules or ending without results.json cannot be promoted. The ledger path uses the same criteria (run_label Earned, writes_after_start 0), only the source of the label moves.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 promote -ledger accepts an Earned zero-write arm and refuses CHEATED, write-after-start, unlabelled, dirty and missing ledger
- [x] #2 results.json path unchanged
- [ ] #3 Live check: lane-lab promotes QD6112 with -ledger and its door run loads the snapshot (live check)
<!-- AC:END -->
