---
id: TASK-75766
title: 'supplyknob: dark town.classSupply, per-class supply rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T21:38:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69370000
card: "supplyknob"
no_milestone: "coordinator decision 2026-12-24 after the class-survival study item 4"
branch: agent/supplyknob
lane: next
ship: dark
verified: U
owns:
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/town/supplypolicy_test.go"
  - "internal/town/chores.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.classSupply.json"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "town.classSupply"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 knob town.classSupply default 0, off changes nothing, on applies the Barbarian, Amazon and Necromancer rows only
- [ ] #2 config hash pinned in release/gates.json
- [ ] #3 bot-lane wiring patch handed to the coordinator
<!-- AC:END -->
