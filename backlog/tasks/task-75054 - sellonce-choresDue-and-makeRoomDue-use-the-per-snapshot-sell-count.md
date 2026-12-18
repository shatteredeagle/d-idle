---
id: TASK-75054
title: 'sellonce: choresDue and makeRoomDue use the per-snapshot sell count'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T14:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69016000
card: "sellonce"
branch: agent/sellonce
lane: next
verified: U
owns:
  - "internal/bot/goal.go"
  - "internal/bot/sellonce_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 17:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbloops-2026-12-18.md (review B, branch agent/fbloops; section numbers there). P4a (finding 4): sellable runs three times per guard look and bypasses its memo (goal.go:617, 624, 627, 2429); apply the four-line patch given in the report. HOT FILE internal/bot/goal.go: one integrator per day and at most one open branch owns it: check git branch/worktrees for another open goal.go owner before starting, and say so in the result. Table test: choresDue gives the same plan, emergency flag and reasons before and after on Sorceress and Paladin snapshots (poverty, low gold, full pack); benchmark of one guard look before and after. No decision change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 same plan/reasons before and after for two classes; guard-look benchmark
<!-- AC:END -->
