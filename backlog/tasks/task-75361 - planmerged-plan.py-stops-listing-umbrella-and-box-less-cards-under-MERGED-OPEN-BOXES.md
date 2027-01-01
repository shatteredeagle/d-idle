---
id: TASK-75361
title: 'planmerged: plan.py stops listing umbrella and box-less cards under MERGED, OPEN BOXES'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T14:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69220000
card: "planmerged"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/planmerged
lane: next
verified: offline
board_note: "closed by board-drift 2026-12-29: merged on origin/main (Merge agent/planmerged a5e1b6da1f); AC2 satisfied by its own wording (the result names why the 21 skp lines were not cleared); follow-up for the skp cards is separate"
partial: true
partial_reason: "21 skp-* cards still need evidence: lines; filed as follow-up card"
result: "plan.py now drops from MERGED, OPEN BOXES the cards with zero boxes, umbrella cards (word umbrella in the card or label umbrella) and cards whose merge commits changed only backlog/ files; python3 tools/backlog/test_plan.py OK (new test per rule). AC2 not done (partial): the 21 skp-* cards ship on and check.py requires a non-empty evidence line, and they are outside this card owns; follow-up card filed. Verified offline only."
evidence: "python3 tools/backlog/test_plan.py; python3 tools/backlog/plan.py --lane merged"
owns:
  - "tools/backlog/plan.py"
  - "tools/backlog/test_plan.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q1-7 (TASK-75027): prefilled evidence reads as a result and the plan list is noisy.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 plan.py MERGED, OPEN BOXES skips cards with zero boxes, umbrella cards and cards whose only commit is the card itself; test per rule
- [x] #2 The 21 prefilled skp-* evidence lines are cleared (or the card result names why not)
<!-- AC:END -->
