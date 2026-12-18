---
id: TASK-75075
title: 'corpseorder: reset first after a death on a backend that can, then chores, no field run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69023000
card: "corpseorder"
branch: agent/corpseorder
lane: next
verified: U
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D) and review E (fblab); owner answer 2026-12-18: coordinator picks. Finding F3 (V): the field corpse run never works (0 of 142 attempts, 5 deaths on the way) and runs in front of the reset that does; the chores run before the reset with the hero naked (death.go:456-470): 98 of 183 failed belt drags fall between a death and the gear returning, 205 poverty rebuy calls with 28 purchases. Depends on corpsebook (merged). Acceptance: (1) with a cycler and a corpse click present and the knob on, the order is respawn, reset, pickup, chores; no field run, no poverty plan before the pickup; two-class test; (2) knob off keeps today's order (the original game); (3) a pickup that truly finds nothing falls back to the poverty rebuild once; (4) lab check: share of deaths with 'recovered in town', deaths during 'Retrieving the corpse' equal to zero. Knob in tuning_bot.go, docs/knobs.md regenerated, ship ON for the lab backend (the rule: new work ships on unless risky); say merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 reset-first order behind a knob, two-class test, fallback once
<!-- AC:END -->
