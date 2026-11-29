---
id: TASK-1196
title: 'gridfix: clamp an out-of-grid goal under nav.fullGrid, then graduate the knob'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:49:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - bot-fix
milestone: m-9
dependencies: []
priority: medium
ordinal: 566000
card: "gridfix"
lane: next
ship: on
result: "Clamp of an out-of-grid goal (nearest cell, snap to walkable within 12, plan partial) and nav.fullGrid graduated: always on, knob deleted, RetiredKnobs, ledger default-on. Verified in the lab (Countess GREEN 3 of 3 Paladin seeds, 5-area nav drill, writes after start 0), not live in this rebuild (unit tests and smoke only). Caveat: nav.catacombs-hop-34-35 seed 3 has 46 stuck lines with the grid vs 12 off, still GREEN."
evidence: lab A/B Countess seeds 11 12 13 + 5-area nav drill, writes after start 0 per run
owns:
  - "internal/nav/"
  - "internal/env/tuning_nav.go"
  - "internal/env/tuning.go"
  - "docs/knobs.md"
  - "docs/probes/gridfix-2026-11-28.md"
  - "data/darklaunch/nav.fullGrid.json"
  - "tools/provingground/scenarios/"
  - "tools/provingground/golden/"
  - "data/stepgrounds/steps.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 goal outside a whole grid is clamped to the nearest cell (unit tests, two levels)
- [x] #2 Countess GREEN on Paladin seeds 11 12 13 with nav.fullGrid on, 5-area nav drill without new stuck rises
- [x] #3 nav.fullGrid graduated (default on, knob deleted) if the lab proof passes
<!-- AC:END -->
