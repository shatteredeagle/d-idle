---
id: TASK-75443
title: 'classchain: rescope the SoloLeveling class chain cards (75309 and its dependents)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T20:43:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69241000
card: "classchain"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/classchain
lane: next
verify: live
verified: U
result: "cards only, nothing ran: 75309 rescoped to Barbarian and Druid rows; 75316/75317/75318/75314 no longer depend on it; 75313 depends on 75306 only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: card edits only"
owns:
  - "backlog/tasks/task-75309 - slclassrecert-data-earned-Andariel-rows-and-seeds-for-Assassin-Amazon-Barbar.md"
  - "backlog/tasks/task-75313 - amakite-Amazon-always-on-distance.md"
  - "backlog/tasks/task-75314 - necro-ab-earned-A-B-Necromancer-SoloLeveling-Start-vs-summoner.md"
  - "backlog/tasks/task-75316 - slstat-arms-SoloLeveling-stat-order-as-a-paired-arm-per-class.md"
  - "backlog/tasks/task-75317 - slmerc-arm-Act-1-merc-with-and-without-the-free-Rogue-no-default-change.md"
  - "backlog/tasks/task-75318 - assassin-range-trap-Fire-Blast-range-probe-trap-burst.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cards only. 75309 is rescoped to Barbarian and Druid earned rows; 75316, 75317, 75318 drop their 75309 dependency; 75313 swaps it for a soft link to TASK-75399; 75314 keeps only 75217. Each edited card has a Rescope 2026-12-22 paragraph with V sources. Done when: preflight clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cards 75309, 75313, 75314, 75316, 75317, 75318 carry a Rescope 2026-12-22 paragraph with V sources and the new dependency lines
- [ ] #2 Live check: none: card edits only (live check)
<!-- AC:END -->
