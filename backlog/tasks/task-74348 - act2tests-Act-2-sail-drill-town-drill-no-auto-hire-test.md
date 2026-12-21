---
id: TASK-74348
title: 'act2tests: Act 2 sail drill, town drill, no-auto-hire test'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T00:16:00Z'
labels:
  - bot
  - drill
  - T2
  - lane-bot
dependencies: []
priority: medium
ordinal: 68731000
card: "act2tests"
no_milestone: "owner fan-out 2026-12-12, matrix rows 2 4 16"
branch: agent/act2tests
lane: next
verified: offline
result: "Lab engine runs on Tower (CHEATED setup, writes after start 0, not live): drill.act2.sail RED on Paladin and Sorceress seed 11 (board locked until The Seven Tombs; a real finding, follow-up card act2sailgate TASK-74349), drill.act2.sail.pending GREEN on both (Jerhyn, Meshif, Kurast Docktown), drill.act2.town GREEN 4/4 (both classes, seeds 11 and 3); no-auto-hire tests pass and fail under two mutations. follow-up: act2sailgate, see report. Not verified in the real game. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
controls: TODO
evidence: "merge commit e3061f6b31. Closed 2026-12-20 (backlog cleanup verify6): lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written"
owns:
  - "tools/provingground/scenarios/questdrill.json"
  - "tools/provingground/scenarios/act2town.json"
  - "tools/provingground/scenarios/tiers.json"
  - "data/stepgrounds/steps.json"
  - "cmd/d2bot/mercact2hire_test.go"
  - "internal/bot/mercact2hire_test.go"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/probes/act2-tests-2026-12-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-12: build the three missing Act 2 tests (matrix rows 16, 2, 4). Done when each is GREEN or RED with evidence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 drill.act2.sail runs on the lab engine for Paladin and Sorceress and asserts area 75
- [x] #2 drill.act2.town runs for Paladin and Sorceress with writes after start 0
- [x] #3 no-auto-hire Go test fails on a mutation and passes on main
<!-- AC:END -->
