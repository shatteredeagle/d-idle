---
id: TASK-76416
title: 'gearlog: gear detail and boss-start line for the G1 readout'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T16:28:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69611000
card: "gearlog"
serves: "evidence"
no_milestone: "logging-only card for the G1 readout, no initiative"
branch: agent/gearlog
lane: next
verify_by:
  - "unit-only"
verified: offline
result: 'merged, not verified live: found-gear line carries detail=<name q= affixes il dur sock dmg ac>; town.BossStartFields and BossStartKV formatter added, unwired (bot wires it). Knobs 0 before, 0 after.'
evidence: 'go test -p 1 ./internal/town on the worker host (TestBossStartKVTwoBuilds, TestBossStartFieldsRig)'
owns:
  - "internal/town/gearlog.go"
  - "internal/town/gearlog_test.go"
  - "internal/town/gearlogrig_test.go"
  - "internal/town/rebuy.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 16:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Data-only logging. Bot wiring (leveler equipped, gear equip, boss start line) is a bot card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 equip: found gear worn carries quality, affixes, durability
- [x] #2 BossStartKV/BossStartFields formatter with two-build test
- [x] #3 no new knob, no behaviour change
<!-- AC:END -->
