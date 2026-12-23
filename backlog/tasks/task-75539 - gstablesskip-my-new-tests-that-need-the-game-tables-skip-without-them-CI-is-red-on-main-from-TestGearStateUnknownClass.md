---
id: TASK-75539
title: 'gstablesskip: my new tests that need the game tables skip without them (CI is red on main from TestGearStateUnknownClass)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T11:27:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69292000
card: "gstablesskip"
no_milestone: "main CI red b29a13498: tests reaching gear tables must skip via gear.Available()"
branch: agent/gstablesskip
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: tests only"
started: 2026-12-23
owns:
  - "internal/town/rebuy_weapon_test.go"
  - "internal/leveler/amazonlauncher_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Audit with an empty D2_TABLES_DIR of every test file this lane added in the last day (leveler, town, bot, power, gearscore, gear, combat, plandata, cmd/d2bot): only these two panic without tables (TestGearStateUnknownClass is the fix worker's, agent/fixred-gearstate). Not mine and left alone: internal/leveler TestJudgeHeroCases and older internal/town tests (TestVisitEndsWithBeltFilled) also panic under an empty tables dir.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestLauncherSlotAndPreferenceNeedTheBuild (internal/leveler) and weaponRig users TestRebuy* (internal/town/rebuy_weapon_test.go) skip with gear.Available() when the tables are absent; verified with D2_TABLES_DIR pointing at an empty dir and D2_DATA_DIR unset
- [ ] #2 Live check: n/a: tests only (live check)
<!-- AC:END -->
