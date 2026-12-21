---
id: TASK-1735
title: 'monxp: areaXPPerKill uses area level instead of the real per-class XP'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-04T19:40:00Z'
updated_date: '2026-12-04T19:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 738000
card: "monxp"
no_milestone: "from monfid1 bot findings"
lane: later
owns:
  - "internal/bot/recoveryxp.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do, still true: internal/bot/recoveryxp.go areaXPPerKill is the 10 x mlvl fit (V code read). Small data fix, low value."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
recoveryxp.go:54 areaXPPerKill is 0.45 to 1.15 x the real mean kill XP (monster-stats-trace B1); use per-class XP from the monster table and the observed kill mix. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is implemented from data and a unit test covers it for two builds
- [ ] #2 The card result says what is verified live and what is not
<!-- AC:END -->
