---
id: TASK-2420
title: >-
  palskills: Paladin skill rows, aura conditions and hammer stand spots from the
  Kolbot read
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 2420000
card: "palskills"
no_milestone: "owner priority 2026-12-05, implements the research findings"
branch: agent/palskills
lane: next
ship: on
verified: U
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
owns:
  - "internal/combat/skillrows.go"
  - "internal/combat/skillrows_test.go"
  - "internal/combat/auraconds_test.go"
  - "internal/combat/aura.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/necro.go"
  - "internal/combat/upkeep.go"
  - "internal/combat/hammerspot.go"
  - "internal/combat/hammerspot_test.go"
  - "internal/combat/rotation.go"
  - "internal/combat/preset.go"
  - "internal/delivery/rotation.go"
  - "data/seeds/heldout.d/palskills.json"
  - "docs/probes/palskills-2026-12.md"
exclusive: []
contracts: []
result: "TODO"
controls: "TODO"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner priority 2026-12-05, implement the research findings for the Paladin: cards kolbotpaladin (2124), kolbotbuffs (2121, Paladin buffs only), hammerspot (1910) wiring. Ideas from Kolbot Attacks/Paladin.js, Precast.js and SoloLeveling (GPL, ideas and numbers only); rules and numbers ours. Done when the offline criteria are ticked; the arena no-regression cells are registered in data/seeds/heldout.d/palskills.json and run when a lab host is free.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 SkillRows profile data: Holy Bolt undead-only filter, Smite no-walk, hold-off from exploding dolls for Blessed Hammer, Holy Shield worn-shield check, buff recast margin per row; tests on Paladin and a second class
- [ ] #2 Aura conditions as data: Redemption by mana and corpse count, travel aura (Vigor), Cleansing while poisoned; round trip through the delivery slot
- [ ] #3 Hammer stand spots wired into the fight behind a per-row Stand flag (ships off)
- [ ] #4 Seeds registered before any run (data/seeds/heldout.d/palskills.json)
- [ ] #5 Arena no-regression: Paladin clvl 16 and 18 Andariel, 8 seeds per arm, A/A at 18, writes after start 0
- [ ] #6 Vengeance driver from none after a Proving Ground row
<!-- AC:END -->
