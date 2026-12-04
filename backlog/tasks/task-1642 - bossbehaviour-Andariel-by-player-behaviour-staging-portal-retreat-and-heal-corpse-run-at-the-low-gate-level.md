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
evidence: docs/probes/boss-behaviour-2026-12-04.md
verified: offline
result: "DONE for the measurement, NOT a pass: kills of 8 per arm: before (boss.behaviour 0) 0, after (boss.behaviour 1) 0; seeds 600-607, Paladin clvl 14 T10 with merc, tip e9d520d34, Mac lab, CHEATED setup, mechanics only, not verified live. Behaviours (default ON via boss.behaviour): arena kit order, boss run from a town start (-from-town), owner Start not stopped by gate skips, staging portal before the door crowd, pre-pull and between-wave top-ups, crowd retreat line and 2 s clear slices (row data), potion before chicken and no crowd retreat / merc-down leave / potion-burst portal while staged, corpse run after a death in the boss arena. After arm: 1 death against 5, 28 retreat trips against 5, still no kill: the crowd at the lair door beats the hero and the merc dies in every cell. Gaps: merc revive in the staged trip, corpse kite-away, clvl 16, Sorceress arm."
controls: "see docs/probes/boss-behaviour-2026-12-04.md section 3 (ten lines filled)"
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
  - "docs/knobs.md"
  - "data/gearTiers/paladin.json"
  - "tools/provingground/golden/setup-banked.tsv"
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
- [x] #1 Arena cells run the board boss run (boss run lines) from a town start
- [x] #2 Potion before chicken in a staged fight; corpse recovery after a boss death from the encounter row; tests fail first
- [x] #3 8 seeds 600-607 per arm measured (before/after), result in the probe doc
<!-- AC:END -->
