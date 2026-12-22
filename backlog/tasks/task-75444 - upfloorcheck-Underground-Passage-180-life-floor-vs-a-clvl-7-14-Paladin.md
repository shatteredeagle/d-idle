---
id: TASK-75444
title: 'upfloorcheck: Underground Passage 180 life floor vs a clvl 7-14 Paladin'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T20:43:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75272
priority: medium
ordinal: 69243000
card: "upfloorcheck"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/followcards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Lab read arm: max life by clvl from earned Paladin, Sorceress and Necromancer runs; then an earned Paladin run through the passage"
owns:
  - "internal/plandata/admission.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CFG (data row). From the Act 1 floors audit GAP 2 (docs/probes/act1-floors-2026-12-22.md on main (merged from agent/act1floors)): the Underground Passage / Dark Wood 180 max-life floor may block a clvl 7-14 Paladin (U: not measured). HARD CONSTRAINT: slgate-none stays (no Sorceress gate level, no antidote field, no andarielGateFromPlan flip). Must not start code before the CFG chain (manasupply, slsmall-town, census3h, drustartband-hero) has merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Measure Paladin max life by level 7-14 from earned runs first
- [ ] #2 Keep, lower or add a waiver for the underground_passage minMaxLife 180 row (areas 10 and 5)
- [ ] #3 Live check: Lab read arm: max life by clvl from earned Paladin, Sorceress and Necromancer runs; then an earned Paladin run through the passage (live check)
<!-- AC:END -->
