---
id: TASK-75546
title: 'amazonretreatloop: fewer retreats before the first attack and per run'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T13:00:00Z'
updated_date: '2026-12-23T15:59:00Z'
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
branch: agent/amazonretreatloop
lane: next
verify: live
verified: U
result: "merged, not verified live: Amazon Andariel row gets maxPreAttackRetreats 2 and retreatNeedsProgress (new row fields, default off, other rows unchanged); config_hash unchanged 91c76e41246d (V effcfg --app after)"
evidence: "go test -p 1 ./internal/boss TestRetreatLoopGuards (Amazon and Sorceress rows)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon Andariel arm averages fewer than 1.6 retreats per board run"
started: 2026-12-23
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounter_test.go"
  - "internal/boss/run.go"
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 2 (55 retreat decisions, 14 before the first attack, 41 after). Cap retreats before the first attack phase and require Andariel hp below the last retreat, or a lower line only while the crowd stands, before another return. Do after amazonrowline (same area, measure the row first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 retreat cap and hp-progress rule with tests on two classes
- [x] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon Andariel arm averages fewer than 1.6 retreats per board run (live check)
<!-- AC:END -->
