---
id: TASK-75362
title: >-
  evfix: correct the nine bulk-stamped 'verified live' evidence lines and label
  the merged-not-verified play cards
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T14:00:00Z'
updated_date: '2026-12-24T22:42:00Z'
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
result: "Offline, not verified live (docs only). AC1/2: the 9 lines were TASK-32631, 47002, 50800, 51600, 64604, 74417, 74442, 74446, 74559 (the ninth, found by script: 74559); each evidence line now ends 'not verified live'. Script (python over backlog/tasks): evidence matches (?<!not )verified live$ and result matches 'not verified|verified live: no|nothing verified live'; before 9 hits, after 0. AC3: 325 Done cards got the label merged-not-verified (335 match now, 10 had it; match = status Done, result has 'not verified live' or 'merged, not verified', owns under internal/{bot,combat,town,loot,supply,quest,nav,route,power,leveler}; baseline 263 on 12-18 has grown); re-run adds 0; tools/backlog/check.py: 0 findings."
evidence: "python3 -I tools/backlog/check.py (0 findings); label and evidence scripts re-run: 0 left; not verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q1-1 and Q1-4 (TASK-75027): the closing classifier was fixed in the ops repo (verifiedwords) but the nine wrong lines and the label were not done. Haiku-sized, mechanical.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The evidence line of each card whose result denies live verification (TASK-50800, 51600, 47002, 74446, 74417, 74442, 32631, 64604 and the ninth named by a script over the 19 'verified live' evidence lines) says 'not verified live'
- [x] #2 Script over backlog/tasks: no card has an evidence line ending 'verified live' whose result says 'not verified', 'verified live: no' or 'nothing verified live' (the script is in the card result)
- [x] #3 Done cards that changed internal/{bot,combat,town,loot,supply,quest,nav,route,power,leveler} with a not-verified result carry the label merged-not-verified (count in the result; baseline 263 on 2026-12-18); check.py clean
<!-- AC:END -->
