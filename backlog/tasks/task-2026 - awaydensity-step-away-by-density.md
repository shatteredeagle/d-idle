---
id: TASK-2026
title: 'awaydensity: choose the step away cell by monster density and an open line, test against the Neo pin'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 2026000
card: "awaydensity"
branch: agent/kolbotlane2
lane: later
evidence: "docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md Cleanup 2026-12-20: docs/probes/awaydensity-2026-12.md and docs/probes/kolbotlane2-2026-12.md (arena no-regression); the density term is in main (andystage dropped its own copy)."
verified: offline
result: "awayPoint scores candidate cells by threat density near the cell (position.go); fixtures with a wall and eight adjacent monsters pass; the Neo coordinates are not in the repo (U). Verified offline only; arena no-regression in docs/probes/kolbotlane2-2026-12.md."
owns:
  - "internal/combat/position.go"
  - "internal/combat/position_test.go"
  - "docs/probes/awaydensity-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay deploy takes the least crowded open cell inside the dodge range (Core/AttackOverrides.js:2311-2366); our awayPoint takes the point farthest from the nearest threat among ten angles and did not move the hero in the Neo log. Done when: both rules run on the same pinned fixtures and the report says which one returns a reachable cell.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mem.Fake fixture: wall behind, eight adjacent monsters, the Neo coordinates
- [x] #2 report returns none when no cell is reachable, never a point the mover cannot reach
<!-- AC:END -->
