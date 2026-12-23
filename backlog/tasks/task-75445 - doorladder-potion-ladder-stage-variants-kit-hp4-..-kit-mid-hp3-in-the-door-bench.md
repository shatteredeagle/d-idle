---
id: TASK-75445
title: >-
  doorladder: potion-ladder stage variants kit-hp4 .. kit-mid-hp3 in the door
  bench
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T20:45:00Z'
updated_date: '2026-12-23T00:21:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69241000
card: "doorladder"
no_milestone: "small data addition to the door bench, no initiative"
branch: agent/doorladder
lane: next
verify: live
verified: U
result: "Six kit-* variants added (stage only, baseline seed block, CHEATED bench-only); unit test and door-apply smoke green offline; merged, not verified live"
evidence: "go test -p 1 ./internal/scenario ./cmd/d2scenario; d2scenario door-apply per variant on the Sorceress row; doorbench.sh plan lists all six"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: the ladder grid runs and door_table.py lists the six kit-* rows"
owns:
  - "data/doorbench/variants.json"
  - "internal/scenario/doorbench_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Potion ladder for the Andariel door bench. Done when doorbench.sh plan lists the six variants and the grid table reads them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 six kit-* variants in data/doorbench/variants.json (stage.belt, stage.pack, seed_block baseline, CHEATED bench-only)
- [x] #2 TestDoorApplyKitLadder: each applies to the Sorceress row and passes Validate
- [ ] #3 Live check: lane-lab: the ladder grid runs and door_table.py lists the six kit-* rows (live check)
<!-- AC:END -->
