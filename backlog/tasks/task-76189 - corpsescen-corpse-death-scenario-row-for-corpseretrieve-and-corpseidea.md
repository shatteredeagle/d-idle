---
id: TASK-76189
title: 'corpsescen: corpse death scenario row for corpseretrieve and corpseidea'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:22:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 69532000
card: "corpsescen"
serves: "evidence"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/corpsescen
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Run the row: grep character died, corpse decision, corpse attempt retrieved=true or corpse: recovered in town; none of the not-found-giving-up or buff-failed lines"
started: 2026-12-30
controls: TODO
owns:
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Row corpse.stonyfield.death-retrieve validates for Sorceress and Paladin, setup golden regenerated
- [ ] #2 Live check: Run the row: grep character died, corpse decision, corpse attempt retrieved=true or corpse: recovered in town; none of the not-found-giving-up or buff-failed lines (live check)
<!-- AC:END -->
