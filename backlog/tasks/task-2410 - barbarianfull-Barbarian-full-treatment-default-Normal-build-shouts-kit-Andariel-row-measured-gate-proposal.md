---
id: TASK-2410
title: 'barbarianfull: Barbarian build, shouts, kit, Andariel row, gate proposal'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 735000
card: "barbarianfull"
no_milestone: "owner decision 2026-12-05: the Barbarian is the next class"
branch: agent/barbarian
lane: next
verified: U
owns:
  - "data/gearTiers/barbarian.json"
  - "internal/scenario/geartier_barbarian_test.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encclass_test.go"
  - "data/seeds/heldout.d/barbarian.json"
  - "docs/probes/barbarian-andariel-2026-12-05.md"
  - "docs/classes/barbarian.md"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/barbarian_shouts_test.go"
  - "internal/combat/barbshouts_test.go"
  - "internal/combat/necro.go"
  - "internal/combat/upkeep.go"
evidence: "offline unit tests (gear tier, encounter row, shout rows); arena cells in docs/probes/barbarian-andariel-2026-12-05.md"
result: "TODO"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner picked the Barbarian as the next class (2026-12-05). Done when: a default Normal build is chosen by arena comparison, shouts are profile rows, the Barbarian has a kit tier and an Andariel row, and Andariel from town is measured at clvl 14 to 22 with 8 registered seeds per cell; a gate row is proposed (not written).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Barbarian gear tiers (data) and Andariel encounter row with tests
- [ ] #2 Shouts and buffs as profile rows with recast margins, inert without the skill, two-class test
- [ ] #3 Seeds registered before any run; build comparison and cells at clvl 14, 16, 18, 20 measured
- [ ] #4 Barbarian gate row proposed in the probe doc
<!-- AC:END -->
