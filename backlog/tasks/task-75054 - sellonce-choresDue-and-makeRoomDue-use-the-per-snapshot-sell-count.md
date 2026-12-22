---
id: TASK-75054
title: 'sellonce: choresDue and makeRoomDue use the per-snapshot sell count'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:55:00Z'
updated_date: '2026-12-18T18:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69016000
card: "sellonce"
branch: agent/sellonce
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): choresDue and makeRoomDue judge the sell count once per snapshot; TestChoresDueJudgesSellsOncePerSnapshot fails before and passes after, plans unchanged for Sorceress and Paladin; no play change. Original result: merged, not verified live; choresDue and makeRoomDue use sellableOnce (4 call sites), same plans for Sorceress and Paladin, at most 1 sell judgement per snapshot"
evidence: "go test -run TestChoresDueJudgesSellsOncePerSnapshot (fails before, passes after); go test ./internal/bot ok; other open goal.go owners at start: bandfix-held, stack019d, stack019e (not this branch); cleanup 2026-12-20: internal/bot/sellonce_test.go on origin/main; merge fb6ed2d95e (agent/sellonce)"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/sellonce_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbloops-2026-12-18.md (review B, branch agent/fbloops; section numbers there). P4a (finding 4): sellable runs three times per guard look and bypasses its memo (goal.go:617, 624, 627, 2429); apply the four-line patch given in the report. HOT FILE internal/bot/goal.go: one integrator per day and at most one open branch owns it: check git branch/worktrees for another open goal.go owner before starting, and say so in the result. Table test: choresDue gives the same plan, emergency flag and reasons before and after on Sorceress and Paladin snapshots (poverty, low gold, full pack); benchmark of one guard look before and after. No decision change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 same plan/reasons before and after for two classes; guard-look benchmark
<!-- AC:END -->
