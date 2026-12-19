---
id: TASK-75085
title: 'boardsweep: close board cards whose work is merged and boxes are true'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T20:40:00Z'
updated_date: '2026-12-18T20:44:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 69028000
card: "boardsweep"
branch: agent/boardsweep
lane: now
verified: U
result: 'Verify 4: 74792 dlnodates (all boxes ticked), 75076 corpseolder (all boxes ticked), 1632 sweepnight (only AC4, the first Act 1 sweep, open, live), 1652 castlen (only AC4, the lab pair, open, live). Not changed because controls: is empty, so Verify or Done would fail check.py: 53103 rung (all ticked, Verify candidate), 74995 srnext (all ticked, Done candidate; merged 6b8373448). Left alone, open work beyond a live check: 983, 1291, 1292, 1454 (Windows drill box open), 1475, 1572, 1594, 2001, 2028, 2049, 2087, 2300, 6910, 9504, 16600, 69108, 69134, 74614, 74675, 74781, 74882, 74539, 74974, 74979, 74969, 74972, 1314, 1331-1334, 1677, 59910, 74321, 75028, 2022, 1658, 2201, 2231, 74864-74866. Uncertain for the owner: 74991 sr-p3b-hashfix (all ticked, merged, Proposed), 2022 potpack and 2028 shrinewell (maybe live-only). Not touched: 51800, 75023, 75060, 74987 (In Progress), 1492 paldiffs (Queued, open branch), 74697 (In Progress, open branch), in-flight names. Evidence: plan.py and drift.py output, git log origin/main.'
evidence: 'python3 -I tools/backlog/plan.py --lane merged and drift.py --summary before; git log origin/main for each merge; backlog check.py 0 findings after edits'
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Housekeeping, owner go 2026-12-18 (item 5). plan.py lists 48 'MERGED, OPEN BOXES' cards and several cards whose work is on main but read Proposed/To Do/In Progress. Close what is provably done and list the rest; never touch a card whose status is Queued or In Progress with an open branch (git branch -r / worktree list), never tick a box that is not true, never edit docs/BACKLOG.md, CHANGELOG, INDEX, OWNERS or STATUS.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 closed cards listed with evidence, uncertain ones listed for the owner
<!-- AC:END -->
