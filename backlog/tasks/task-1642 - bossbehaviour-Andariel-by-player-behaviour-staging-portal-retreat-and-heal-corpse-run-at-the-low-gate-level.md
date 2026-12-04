---
id: TASK-1642
title: 'bossbehaviour: Andariel by player behaviour (staging portal, retreat and heal, corpse run) at the low gate level'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T18:52:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 737000
card: "bossbehaviour"
no_milestone: "follow-up of arenagates and clips (boss arena family)"
branch: agent/bossbehaviour
lane: next
verified: U
controls: TODO
owns:
  - "cmd/d2scenario/bossarena.go"
  - "cmd/d2scenario/bossarena_test.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/kitorder_test.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/crowd_test.go"
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/bot/death.go"
  - "internal/bot/bosscorpse_test.go"
  - "internal/env/tuning_boss.go"
  - "data/seeds/heldout.json"
  - "docs/probes/boss-behaviour-2026-12-04.md"
  - "internal/boss/run.go"
  - "internal/boss/encounter_test.go"
  - "internal/combat/crowd.go"
  - "internal/bot/geargate.go"
  - "internal/bot/tryban_test.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/adapters.go"
  - "internal/combat/mercfield.go"
  - "internal/bot/earlyexit.go"
  - "internal/bot/earlyexit_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Arena cells run the board boss run (boss run lines) from a town start
- [ ] #2 Potion before chicken in a staged fight; corpse recovery after a boss death from the encounter row; tests fail first
- [ ] #3 8 seeds 600-607 per arm measured (before/after), result in the probe doc
<!-- AC:END -->
