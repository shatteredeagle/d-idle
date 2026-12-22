---
id: TASK-75075
title: >-
  corpseorder: reset first after a death on a backend that can, then chores, no
  field run
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
updated_date: '2026-12-18T20:36:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69023000
card: "corpseorder"
branch: agent/corpseorder
lane: next
verified: live
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/bot/corpsereset.go"
  - "internal/bot/corpsereset_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): reset-first order live: \"corpse: reset first\" 2388 lines in 61 earned arm logs, \"reset-first fallback\" 3, and 0 \"Retrieving the corpse\" lines (no field retrieval before the pickup). The knob 1 vs 0 A/B named in the result was not run. Original result: merged, not verified live. Knob bot.corpseResetFirst (default 1): with a Cycler and a corpse click, after a death the order is respawn, reset, town pickup, one chore round; no field run, no poverty plan or death-spot sweep before the pickup; knob 0 keeps the original order; a pickup that finds nothing queues one poverty rebuild. Build-specific: none (class-neutral); data in the knob table. Live check: the A/B is knob 1 vs 0 on the same pin (lane-lab pair): share of deaths with 'corpse: recovered in town', deaths during 'Retrieving the corpse' equal to zero, lines 'corpse: reset first' and 'corpse: reset-first fallback'; owns widened to corpsereset.go and corpsereset_test.go on the coordinator's word (2026-12-18)."
evidence: "go test -p 1 ./internal/bot (TestResetFirstOrderAfterDeath, TestResetFirstFallbackOnce, TestResetFirstChoresAfterPickupOnce; Paladin and Sorceress), go test ./internal/env ./tools/knobdump; cleanup 2026-12-20: grep in the arm bot logs of night-2026-12-18-L; merge 06411e834f (agent/corpseorder)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D) and review E (fblab); owner answer 2026-12-18: coordinator picks. Finding F3 (V): the field corpse run never works (0 of 142 attempts, 5 deaths on the way) and runs in front of the reset that does; the chores run before the reset with the hero naked (death.go:456-470): 98 of 183 failed belt drags fall between a death and the gear returning, 205 poverty rebuy calls with 28 purchases. Depends on corpsebook (merged). Acceptance: (1) with a cycler and a corpse click present and the knob on, the order is respawn, reset, pickup, chores; no field run, no poverty plan before the pickup; two-class test; (2) knob off keeps today's order (the original game); (3) a pickup that truly finds nothing falls back to the poverty rebuild once; (4) lab check: share of deaths with 'recovered in town', deaths during 'Retrieving the corpse' equal to zero. Knob in tuning_bot.go, docs/knobs.md regenerated, ship ON for the lab backend (the rule: new work ships on unless risky); say merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 reset-first order behind a knob, two-class test, fallback once
<!-- AC:END -->
