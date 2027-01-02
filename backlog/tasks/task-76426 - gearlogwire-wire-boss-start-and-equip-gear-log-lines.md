---
id: TASK-76426
title: 'gearlogwire: wire boss-start and equip gear log lines'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-02T17:13:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69612000
card: "gearlogwire"
serves: "evidence"
no_milestone: "logging-only wiring for the G1 readout, no initiative"
branch: agent/gearlogwire
lane: next
verified: U
owns:
  - "internal/boss/run.go"
  - "internal/boss/gearlogwire_test.go"
  - "internal/leveler/equip.go"
  - "internal/leveler/leveler.go"
  - "internal/leveler/gearlogwire_test.go"
  - "internal/bot/leveling.go"
  - "internal/bot/contracts.go"
  - "internal/bot/gearlogwire_test.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/gearlogwire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Wires town.BossStartFields and WornItemKV (card gearlog) into log lines only. Done when the lines exist; merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 boss start gear line logged once per boss run before the first phase, nothing on a nil snapshot
- [ ] #2 gear equip and leveler: equipped lines carry the swapped-in item detail
- [ ] #3 two-build test, knobs 0 before and 0 after
<!-- AC:END -->
