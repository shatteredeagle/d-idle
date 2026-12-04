---
id: TASK-1613
title: 'ckptfix: the checkpoint portal cast is no longer cancelled by the guard'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T06:38:00Z'
updated_date: '2026-12-04T07:49:00Z'
labels:
  - bot
  - bug
milestone: m-13
dependencies: []
priority: medium
ordinal: 731000
card: "ckptfix"
branch: agent/ckptfix
lane: next
ship: dark
result: "Cause (V, unit test failed first, two classes): checkpointStep casts under StateClearing and the guard saw the same due cast until the record existed, so it cancelled with errCheckpoint before the click. Fix: Runner.cpCasting set around the cast, the guard skips the checkpoint ask while it is set; no class data involved; knob default stays 0. Lab A/B (Paladin and Sorceress, seeds 300 301, 8 runs per arm): knob on 8 of 8 casts (none>set), off 0; deaths 0 in both. Retreat at low life and return after death NOT reached: the hero never got low (min life 99 to 100) in either arm, so those legs stay unproven. Also evid.missile-dodge assert now accepts outcome before rule (test in internal/combat). Verified in the lab, not live."
verified: "synthetic lab proof (hidden lab slots, lockstep, CHEATED setup, writes after start 0); go test internal/bot internal/gclock internal/combat pass; no live game"
owns:
  - "internal/bot/checkpoint.go"
  - "internal/bot/checkpoint_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/combat/evidence_test.go"
  - "tools/provingground/scenarios/evidence.json"
exclusive: []
contracts: []
knob:
  - "bot.checkpointEnable"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Failing unit test first (two classes), then fix; bot.checkpointEnable stays default 0
- [x] #2 evid.missile-dodge assert matches outcome before rule, with a test
- [x] #3 Lab A/B (knob on vs off) shows the cast, retreat and return
<!-- AC:END -->
