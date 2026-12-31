---
id: TASK-75766
title: 'supplyknob: dark town.classSupply, per-class supply rows'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T21:38:00Z'
updated_date: '2026-12-25T00:20:00Z'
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
result: "merged, not verified live: knob town.classSupply (default 0, dark) + internal/town/supplypolicy.json rows (Barbarian, Amazon, Necromancer: beltTrigger 0, tripMinHPPotions 4); the town trip reasons (internal/town/chores.go) read it via town.SupplyPolicy; bot-lane kit gates NOT wired (patch in the report). config_hash 3bfa54b6a527 -> e1ed46562f83"
evidence: "go test -p 1 ./internal/town ./internal/env (TestSupplyPolicy, TestClassSupplyTrip: Barbarian vs Sorceress/Paladin, knob off identical); arm test is card supplyarm"
owns:
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/town/supplypolicy_test.go"
  - "internal/town/chores.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.classSupply.json"
  - "release/gates.json"
  - "docs/knobs.md"
  - "backlog/tasks/task-75767 - supplyarm-earned-arms-of-Barbarian-Amazon-Necromancer-with-town.classSupply-on-vs-off.md"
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
- [x] #1 knob town.classSupply default 0, off changes nothing, on applies the Barbarian, Amazon and Necromancer rows only
- [x] #2 config hash pinned in release/gates.json
- [x] #3 bot-lane wiring patch handed to the coordinator
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

NOT-EXERCISED: town.classSupply is 0 (source default) in every stored effcfg.json; needed: an Earned arm with the knob on (card supplyarm TASK-75767) on a pin containing 4fb01c0391.
