---
id: TASK-75818
title: 'tspilots23: quiver reserve and portal timing pilot rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:42:00Z'
labels:
  - ops
  - drill
  - lane-lab
dependencies:
  - TASK-75817
priority: medium
ordinal: 69393000
card: "tspilots23"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tspilots23
lane: next
ship: on
evidence: d2scenario validate passes for both rows; must-fail checks pass offline
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/pilot-quiver-reserve.json"
  - "tools/provingground/scenarios/pilot-portal-timing.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 8 (section 4.2). Two S1b rows. Quiver reserve (quivercheck TASK-75802): Amazon in town with gold for a bow but not for arrows; assert no bow bought without arrow money, a worn launcher with ammo 0 makes the next trip buy arrows first, zero 'launcher without quiver' lines in 5 virtual minutes (the line still appears in Amazon arm SXA26717 on 2026-12-25: check whether that pin has the fix before closing; possible FAIL). Portal timing (portalms TASK-75790, bot.portalCastMs and portalWalkMs 3000 to 2000): Sorceress and Paladin at a safe spot cast and take a town portal 20 times, p90 cast-to-town at most 4000 virtual ms, zero missed entries (whether the scenario runner can time a portal cast without the bot is U: say so in the result if not). The hero lane supplies the assert lines if they are missing (report it). Rows are built and validated offline; the live run needs ONE slot at the end (lab lane runs it). Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Quiver row: assert no bow bought without arrow money; worn launcher with ammo 0 buys arrows first; zero 'launcher without quiver' lines in 5 virtual minutes; every write a ledgered pre verb and no_writes asserted
- [ ] #2 Quiver row has a must-fail arm that does not satisfy the assert and a second build
- [ ] #3 Portal row: 20 casts, p90 cast-to-town at most 4000 virtual ms, zero missed entries; timing in virtual time only
- [ ] #4 Portal row has a must-fail arm (2000 vs 3000 ms discriminates or the row is dropped) and a second class
- [ ] #5 d2scenario validate passes for both rows
- [ ] #6 Live: one slot for each row; may stay unticked, moves to docs/live-checks.md
<!-- AC:END -->
