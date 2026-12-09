---
id: TASK-25728
title: 'bfdata: bot data fixes from decomp45-50 synthesis (ranks 1,2,4)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T05:59:00Z'
labels:
  - bot
  - bot-fix
milestone: m-25
dependencies: []
priority: medium
ordinal: 25613000
card: "bfdata"
branch: agent/bfdata
lane: next
verified: U
owns:
  - "internal/danger"
  - "internal/boss/act1.go"
  - "internal/boss/hazard.go"
  - "internal/boss/boss_test.go"
exclusive: []
contracts: []
result: "Ranks 1, 2, 4 shipped (unblockable rows, elem-only damage, Raven comment and hazard name); ranks 3, 5, 6, 7 skipped as play-changing. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Ranks 3,5,6,7 skipped: they steer play (PackDanger, boss hazard Do, DangerHitMs, ShooterPeak).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 unblockable rows vampire2-9 and missing skmage
- [x] #2 El loop for elem-only monsters
- [x] #3 Blood Raven comment and hazard name
<!-- AC:END -->
