---
id: TASK-75867
title: 'tspilotfix: log_line assert allows an explicit min 0'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T03:47:00Z'
updated_date: '2026-12-26T04:26:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69399000
card: "tspilotfix"
no_milestone: "scenario runner pilots"
branch: agent/tspilotfix
lane: next
ship: on
evidence: go test -short ./internal/scenario ./cmd/d2scenario ok; d2scenario validate ok (452 scenarios); setup-golden unchanged
verify: live
verified: offline
result: "merged, not verified live: log_line min 0 (explicit) allows zero lines; pilot treatment rows use it"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next Barbarian pilot treatment runs with zero fights read GREEN on assert 2"
started: 2026-12-25
owns:
  - "internal/scenario/"
  - "tools/provingground/scenarios/pilot-barb-gohome.json"
  - "docs/process/proving-ground.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The log_line assert could not say at most N with zero allowed, so the Barbarian pilot read RED when the hero went home with zero fights, the desired outcome (6 of 12 live runs).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 log_line accepts an explicit min 0 (zero lines pass with a positive max); a missing min is unchanged
- [x] #2 both Barbarian pilot treatment rows carry min 0 on the combat fight start assert
- [x] #3 unit tests cover min 0, missing min and max 0
- [ ] #4 Live check: the next Barbarian pilot treatment runs with zero fights read GREEN on assert 2 (live check)
<!-- AC:END -->
