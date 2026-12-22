---
id: TASK-75400
title: 'hygsweep: in_progress_idle and dead_dependency sweep of the backlog cards over baseline'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T18:06:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69232000
card: "hygsweep"
no_milestone: "coordinator ready list 2026-12-22 (hygiene sweeps)"
branch: agent/hygsweep
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "tools/backlog/hygiene.py --check-baseline shows in_progress_idle <= 10 and dead_dependency <= 32 on main after merge"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 in_progress_idle cards (75128 fkline, 75303 amaquiver, mercplayer, readlean, apiwordsshort, uiarthero2 and any others the report lists) are moved by tools/backlog/reap_stale.py rules to To Do/Deferred, or get a real branch; each change justified in result
- [ ] #2 dead_dependency cards 75128 fkline and 75132 dxshipcheck have a correct dependencies line
- [ ] #3 Live check: tools/backlog/hygiene.py --check-baseline shows in_progress_idle <= 10 and dead_dependency <= 32 on main after merge (live check)
<!-- AC:END -->
