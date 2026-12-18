---
id: TASK-75044
title: 'd2botgc3: switch the remaining per-unit friendly callers to the per-snapshot lookup'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T14:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69012000
card: "d2botgc3"
branch: agent/d2botgc3
lane: now
verified: U
owns:
  - "cmd/d2bot/behaviors.go"
  - "internal/d2dcombat/rig.go"
  - "internal/d2dcombat/rig_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of d2botgc2 (TASK-75037): callers still on the per-unit IsFriendly in closures: cmd/d2bot/behaviors.go:254 and internal/d2dcombat/rig.go:111 and :133 (both bot lane). Switch them to combat.IsFriendlyIn / FriendlyWhyIn with the per-snapshot Friendlies result. Two callers in the lab lane (cmd/bossrun/main.go:166, cmd/fiddyn/arrive.go:273) are report-only: list them for a lab card. Decisions unchanged: equality tests for Sorceress and Paladin; benchmarks allocs/op before and after.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 three callers switched, equality test for two builds, bench before and after
<!-- AC:END -->
