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

## CI-equivalent command (V, ran 2026-12-23 on this branch)
Two gates decide whether a test needs game data, and CI has neither: (1) `sim.RealDB` (internal/town/sim/env.go:31, used by sim.NewRig, so every town/leveler judge rig) skips unless `$D2_MPQ_DIR/d2data.mpq` (default /tmp/d2mpq) exists; (2) `gear.Available()` (internal/gear/tables.go:543) errors unless the extracted tables exist in `$D2_TABLES_DIR` (default the user cache dir; `D2_DATA_DIR` would extract them). A test that touches the gear tables WITHOUT calling gear.Available() panics ('gear: tables not extracted'). Note `realDB` in internal/leveler/class_test.go hardcodes /tmp/d2mpq (no env override) and skips when absent.
Recipe every worker uses before reporting a test change:
`E=$(mktemp -d); D2_MPQ_DIR=$E D2_TABLES_DIR=$E env -u D2_DATA_DIR go test -short -p 1 -count=1 ./internal/leveler ./internal/town ./internal/combat ./internal/gear ./internal/bot`
Result on this branch: everything ok except internal/leveler TestGearStateUnknownClass (fixed on agent/fixred-gearstate). The earlier D2_TABLES_DIR-only recipe was too strict for town (it still found /tmp/d2mpq) and too weak for judge tests; use both variables.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestLauncherSlotAndPreferenceNeedTheBuild (internal/leveler) and weaponRig users TestRebuy* (internal/town/rebuy_weapon_test.go) skip with gear.Available() when the tables are absent; verified with D2_TABLES_DIR pointing at an empty dir and D2_DATA_DIR unset
- [ ] #2 Live check: n/a: tests only (live check)
<!-- AC:END -->
