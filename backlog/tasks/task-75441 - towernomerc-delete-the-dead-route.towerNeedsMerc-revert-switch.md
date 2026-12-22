---
id: TASK-75441
title: 'towernomerc: delete the dead route.towerNeedsMerc revert switch'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T20:42:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69241000
card: "towernomerc"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/followcards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Lab read arm: grep the lab arm files for route.towerNeedsMerc=1 (none armed = safe to delete); then the earned Tower guard run keeps today's floors"
owns:
  - "internal/env/tuning_route.go"
  - "internal/task/route.go"
  - "internal/bot/routeguard.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CFG: removes a knob, so release/gates.json config_hash moves; the coordinator bumps it at merge. Evidence: agent/darkcand docs/probes/darkcand-2026-12-22.md section route.towerNeedsMerc (V: default 0, readers task/route.go:78 and bot/routeguard.go:40,128, no preset sets it). Legacy revert switch for the loosened ADR 0011 rule. Must not start code before the CFG chain (manasupply, slsmall-town, census3h, drustartband-hero) has merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Confirm no arm or preset sets route.towerNeedsMerc=1
- [ ] #2 Remove the knob, w.TowerNeedsMerc and the branch at internal/task/route.go:78 and routeguard.go:40,128
- [ ] #3 Live check: Lab read arm: grep the lab arm files for route.towerNeedsMerc=1 (none armed = safe to delete); then the earned Tower guard run keeps today's floors (live check)
<!-- AC:END -->
