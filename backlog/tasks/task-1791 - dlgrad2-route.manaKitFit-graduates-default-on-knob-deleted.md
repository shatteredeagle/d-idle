---
id: TASK-1791
title: 'dlgrad2: route.manaKitFit graduates default-on, knob deleted'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T04:03:00Z'
updated_date: '2026-12-05T04:49:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 752000
card: "dlgrad2"
no_milestone: "follows the dlmana2 probe"
branch: agent/dlgrad2
lane: now
verified: live
evidence: "docs/probes/mana-kit-fit-2026-12-04.md (card dlmana2, Mac lab run, 8 seeds 930-937 x 2 arms, writes after start 0): blocked-monastery lines 290 (knob 0) to 50 (knob 1), deaths 3 vs 4 all at the Monastery Gate, invariants about equal. go test -p 1 ./internal/env ./internal/task ./internal/bot ./internal/gclock green."
result: "route.manaKitFit graduated on by the owner (2026-12-04): the road and tower mana floor scales to the hero's max mana (fillManaKit, classtraits manaKitBarPct) for every run; knob deleted per docs/process/dark-launch.md (retired_route_manaKitFit.go keeps old tuning files loadable), ledger row default-on, docs/knobs.md regenerated. Tests: Sorceress at 35 and 65 max mana open with 1 potion and closed with 0, 100 mana keeps the flat 2, Necromancer keeps the flat floor, Paladin has no mana floor. HONEST CAVEAT: the dlmana2 criterion 'no blocked ... mana potions line' was NOT met (50 lines remain, all '0 mana potions < 1') and deaths were 3 vs 4 (not a measurable difference); the owner graduated on the 83 percent drop in blocked lines. Follow-up measurement card roadmanasupply."
controls: "rollback is a revert of this commit (the knob is gone); the sandbox invariant monitor and the route.manakitfit-sorc row (tools/provingground/scenarios/manakitfit.json, its knob-0 arm no longer exists) watch it. Build-specific part: the Sorceress percent lives in classtraits.json manaKitBarPct; classes with 0 keep the flat count."
owns:
  - "internal/env/tuning_route.go"
  - "internal/env/retired_route_manaKitFit.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/manakitfit_test.go"
  - "internal/task/world.go"
  - "internal/task/manakit_test.go"
  - "internal/d2/classtraits.go"
  - "data/darklaunch/route.manaKitFit.json"
  - "docs/knobs.md"
  - "backlog/tasks/task-1792 - roadmanasupply-why-the-Sorceress-runs-out-of-mana-potions-on-the-Monastery-road.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-04 to graduate the dark-launch knob route.manaKitFit after the dlmana2 probe. Done when: the knob is deleted, the behaviour is the default, tests and the ledger follow.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob deleted, default behaviour on, tests for Sorceress and Paladin
- [x] #2 ledger row default-on, knobs.md regenerated
<!-- AC:END -->
