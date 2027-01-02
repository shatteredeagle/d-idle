---
id: TASK-76426
title: 'gearlogwire: wire boss-start and equip gear log lines'
status: Verify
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
  - "internal/leveler/equip_sim_test.go"
  - "internal/bot/leveling.go"
  - "internal/bot/contracts.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/gearlogwire_test.go"
verify_by:
  - "unit-only"
result: 'merged, not verified live: new line `boss start gear boss=<name> <slots> skills packHP ... tome` once per boss run before the first phase (was none); `gear equip` and `leveler: equipped` lines gain `detail=<item>` for the swapped-in item (was swaps/swap only). Knobs 0 before, 0 after. Next arm log: grep "boss start gear", "gear equip", "leveler: equipped".'
evidence: 'go test -p 1 ./internal/boss ./internal/leveler ./cmd/d2bot ./internal/bot (TestLogStartTwoBuilds, TestEquipReportsItemKV, TestBossGameStartFields)'
exclusive: []
contracts: []
updated_date: '2027-01-02 18:46'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Wires town.BossStartFields and WornItemKV (card gearlog) into log lines only. Done when the lines exist; merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss start gear line logged once per boss run before the first phase, nothing on a nil snapshot
- [x] #2 gear equip and leveler: equipped lines carry the swapped-in item detail
- [x] #3 two-build test, knobs 0 before and 0 after
<!-- AC:END -->
