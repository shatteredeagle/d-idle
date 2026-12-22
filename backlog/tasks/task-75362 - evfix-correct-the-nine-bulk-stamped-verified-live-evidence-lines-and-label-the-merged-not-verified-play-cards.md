---
id: TASK-75362
title: 'evfix: correct the nine bulk-stamped ''verified live'' evidence lines and label the merged-not-verified play cards'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T14:00:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69221000
card: "evfix"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/evfix
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q1-1 and Q1-4 (TASK-75027): the closing classifier was fixed in the ops repo (verifiedwords) but the nine wrong lines and the label were not done. Haiku-sized, mechanical.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The evidence line of each card whose result denies live verification (TASK-50800, 51600, 47002, 74446, 74417, 74442, 32631, 64604 and the ninth named by a script over the 19 'verified live' evidence lines) says 'not verified live'
- [ ] #2 Script over backlog/tasks: no card has an evidence line ending 'verified live' whose result says 'not verified', 'verified live: no' or 'nothing verified live' (the script is in the card result)
- [ ] #3 Done cards that changed internal/{bot,combat,town,loot,supply,quest,nav,route,power,leveler} with a not-verified result carry the label merged-not-verified (count in the result; baseline 263 on 2026-12-18); check.py clean
<!-- AC:END -->
