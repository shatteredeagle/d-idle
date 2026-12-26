---
id: TASK-75379
title: 'doorstage: door bench stage writes on a from_save row (bench_stage)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T15:03:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69228000
card: "doorstage"
no_milestone: "worker card"
branch: agent/doorbench-stage
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: U
result: 'pre.bench_stage exempts belt, pack and merc stage writes on a from_save row for the door bench only; the row is CHEATED (Unverified); normal earned rows stay refused; lane line for data/doorbench added. Offline only, not verified live.'
live_check: "run a staged door bench variant (potions-high, merc-on) on the earned snapshot on the worker host (lane-lab); label must read Unverified"
owns:
  - "internal/scenario/earned.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/doorbench.go"
  - "internal/scenario/doorbench_test.go"
  - "tools/lanes/lanes.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: door bench stage variants were refused by validateFromSave. Done when: bench-only exemption, CHEATED label, lane line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pre.bench_stage exempts belt/pack/merc stage writes on a from_save row; normal earned rows still refused
- [x] #2 bench row builds CHEATED setup (Unverified), tested for two classes
- [x] #3 data/doorbench/ mapped to lane lab in tools/lanes/lanes.tsv
- [ ] #4 Live check: run a staged door bench variant (potions-high, merc-on) on the earned snapshot on the worker host (lane-lab); label must read Unverified (live check)
<!-- AC:END -->
