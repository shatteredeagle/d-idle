---
id: TASK-75442
title: 'andydoorpotions: unify the five potion numbers at the Andariel door'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T20:43:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69242000
card: "andydoorpotions"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/followcards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Lab read arm: log which potion number the live board path reads at the door (U today), then an earned Paladin door run"
owns:
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CFG (data row). From the Act 1 floors audit docs/probes/act1-floors-2026-12-22.md GAP 3 (on main (merged from agent/act1floors)). HARD CONSTRAINT: slgate-none stays (no Sorceress gate level, no antidote field, no andarielGateFromPlan flip). Which number the live board path reads is U. Must not start code before the CFG chain (manasupply, slsmall-town, census3h, drustartband-hero) has merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One table of the five numbers (board 1, campaign gate 4, Paladin door 6 encounters.json:64, Sorceress/Necromancer door 1, shopping 8) and which governs the board path
- [ ] #2 Paladin door set to 1 like the others, or the reason for 6 documented
- [ ] #3 Live check: Lab read arm: log which potion number the live board path reads at the door (U today), then an earned Paladin door run (live check)
<!-- AC:END -->
