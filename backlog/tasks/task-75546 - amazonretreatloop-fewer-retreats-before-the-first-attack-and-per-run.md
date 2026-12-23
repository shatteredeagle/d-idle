---
id: TASK-75546
title: 'amazonretreatloop: fewer retreats before the first attack and per run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75543
priority: medium
ordinal: 69299000
card: "amazonretreatloop"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazoncards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon Andariel arm averages fewer than 1.6 retreats per board run"
started: 2026-12-23
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounter_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 2 (55 retreat decisions, 14 before the first attack, 41 after). Cap retreats before the first attack phase and require Andariel hp below the last retreat, or a lower line only while the crowd stands, before another return. Do after amazonrowline (same area, measure the row first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 retreat cap and hp-progress rule with tests on two classes
- [ ] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon Andariel arm averages fewer than 1.6 retreats per board run (live check)
<!-- AC:END -->
