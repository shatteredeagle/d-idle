---
id: TASK-75888
title: 'evalclose2: close Verify cards the assertrows1 rows PASSed'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T07:42:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69404000
card: "evalclose2"
no_milestone: "board hygiene"
branch: agent/evalclose2
lane: next
verified: U
result: "merged, board hygiene only: 11 mechanism cards closed (TASK-75188, 75461, 75781, 75736, 75529, 75531, 75344, 74375, 75052, 5430, 53601) on evaluate.py PASS over night-2026-12-24-AF; no code"
evidence: "python3 -I tools/provingground/asserts/evaluate.py --card <ids> ~/.cache/andyrecert/night-2026-12-24-AF; python3 -I tools/backlog/hygiene.py --check --vs origin/main; tools/preflight-local.sh"
controls: "left in Verify: 75266 and 75217 (closing makes 75246, 75218, 75314 dead_dependency), 75185 75265 75279 75372 75246 75343 1575 (assert is not the card outcome check)"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-25: a mechanism card closes on the mechanism assert alone when the line fires in an earned arm. Why: 20 cards PASSed the TASK-75879 rows over night-2026-12-24-AF and sat in Verify. Done when: the mechanism ones are Done with verified: live and an evidence line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 11 mechanism cards closed on the assert evaluator PASS (Earned arm, writes 0, pin contains merge)
- [x] #2 9 PASS cards left open with reasons in the evidence line
<!-- AC:END -->
