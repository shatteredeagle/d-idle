---
id: TASK-74358
title: 'act2sailgate: Seven Tombs word reads cleared at Duriel''s death (sail unlocks)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T01:55:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 68733000
card: "act2sailgate"
branch: agent/act2sailgate
lane: next
verified: offline
evidence: "merged via queue #3156 (commit 599b045, 2026-12-13); not verified live. Closed 2026-12-20 (backlog cleanup verify6): bot fix proven by a runtime red-before/green-after test; no play-behaviour claim made"
owns:
  - "cmd/d2bot/task.go"
  - "cmd/d2bot/task_test.go"
exclusive: []
contracts: []
result: "Cause: the Seven Tombs word gets bit 5 at Duriel's death and bits 13/3 at Tyrael, never bit 1, so the reader never gave Cleared and act2_done stayed locked. Fix: cmd/d2bot clearedBits maps bits 5|13 of seven_tombs to StageCleared (exact evidence), no setup write needed. Not verified live (offline reader test only; bit meanings S/V per data/questspec/act2.json). Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: drill.act2.sail red, board says locked until The Seven Tombs. Done when: reader reads Duriel dead as cleared.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 reader maps Seven Tombs bit 5/13 to cleared, test red on main then green
<!-- AC:END -->
