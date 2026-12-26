---
id: TASK-75376
title: 'act1endrow: earned Paladin Andariel kills as the Act 1 verdict data'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T14:58:00Z'
labels:
  - docs
  - chore
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69227000
card: "act1endrow"
branch: agent/act1docs
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
epic: epic-act1
verify: live
verified: offline
result: "Docs and data only: six earned Paladin Andariel kills recorded (V, lab run dirs); Act 2 entry NOT recorded by the row, needed assert stated. Not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a lab row that stops on act1_done word 7 and records area 40 reads GREEN earned on the pinned tip"
owns:
  - "data/questboard/act1-earned.json"
exclusive: []
contracts: []
evidence: "read ledger.jsonl and results.json of SXP6120-6123, 6140, 6141; data/questboard/act1-earned.json; merge c240b9d5c8 of agent/act1docs on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Data file lists the six earned Paladin Andariel kills read from the lab run dirs, with the pin and writes after start
- [x] #2 The file states what the row does not yet record (Act 2 entry, word 7) and the assert the lab row needs
- [ ] #3 Live check: a lab row that stops on act1_done word 7 and records area 40 reads GREEN earned on the pinned tip (live check)
<!-- AC:END -->
