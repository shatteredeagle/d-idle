---
id: TASK-76080
title: 'missiledodge-hero: delete combat.missileDodge knob and sidestep code'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T17:56:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
lane_note: "ships after missiledodge-core (76079); order is by queueing, not by card dependency"
priority: low
ordinal: 69482000
card: "missiledodgehero"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/missiledodge-hero
lane: next
ship: on
result: "combat.missileDodge knob, sidestepMissiles, noteMissilesUnmet, dangerousMissiles, missileKinds and the evid tests deleted; behaviour equals default 0; merged, not verified live"
evidence: go vet + go test -p 1 ./internal/combat ./internal/env green; go vet ./internal/bot ./cmd/d2bot clean; no combat.missileDodge key in tuning_combat.go
verified: U
owns:
  - "internal/combat/dodge.go"
  - "internal/combat/fight.go"
  - "internal/combat/dodge_test.go"
  - "internal/combat/evidence_test.go"
  - "internal/combat/castfirst.go"
  - "release/gates.json"
  - "internal/env/retired_combat_missileDodge.go"
  - "backlog/tasks/task-76079 - missiledodge-core-register-retired-key-combat.missileDodge.md"
  - "internal/env/tuning_combat.go"
  - "backlog/tasks/task-76081 - missiledodge-commons-scenarios-knobs.md-and-goldens-for-retired-combat.missileDodge.md"
exclusive: []
contracts: []
knob:
  - "combat.missileDodge"
updated_date: '2026-12-28 18:51'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Hero slice of TASK-76076. After the core card. docs/knobs.md is generated: regenerate it here only if the hygiene check demands, else the commons card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob and sidestep code deleted, behaviour equals today's default 0
- [x] #2 go vet and go test -p 1 ./internal/combat ./internal/env green
<!-- AC:END -->
