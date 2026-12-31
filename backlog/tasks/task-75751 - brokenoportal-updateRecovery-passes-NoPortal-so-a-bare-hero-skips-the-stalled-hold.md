---
id: TASK-75751
title: 'brokenoportal: updateRecovery passes NoPortal so a bare hero skips the stalled hold'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T18:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69367000
card: "brokenoportal"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/brokenoportal
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Druid R1 arm arriving in Act 2 with 0 potions and no TP logs 'recovery: start' inside the stalled hold"
started: 2026-12-24
owns:
  - "internal/bot/broke.go"
  - "internal/bot/broke_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24, pairs with act2kit (TASK-75750, agent/act2kit c9802e6e8b): resource.RecoveryInput.NoPortal exists only on that branch; broke.go:77 does not set it, so the hero-lane fix does nothing. Branch is based on agent/act2kit and merges after it (in step). Small.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 updateRecovery sets NoPortal: !in.HasTP in the resource.RecoveryInput literal; a test with a stalled previous recovery inside the hold starts recovery for a bare hero (no TP, potions under floor) and not for one with a TP, for two builds
- [ ] #2 recoveryAreaBase, starveStepEx and kitSafeTier at clvl 15 checked: result says whether the bare hero farms Blood Moor or Cold Plains and why
- [ ] #3 Live check: Druid R1 arm arriving in Act 2 with 0 potions and no TP logs 'recovery: start' inside the stalled hold (live check)
<!-- AC:END -->
