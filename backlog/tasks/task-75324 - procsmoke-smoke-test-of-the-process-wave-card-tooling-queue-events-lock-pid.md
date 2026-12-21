---
id: TASK-75324
title: 'procsmoke: smoke test of the process wave (card tooling, queue events, lock pid)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T20:10:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69193000
card: "procsmoke"
no_milestone: "process wave smoke test"
branch: agent/board-smoke
lane: next
verify: live
verified: offline
result: smoke test card; tooling check only
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "queue events.jsonl has queued/merged lines for this item; the lock pid file has 5 fields during the merge; no -> Queued sync commit on main"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
evidence: new_task.py --worker then finish.py, preflight clean
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Smoke test of the 2026-12-21 process wave. Done when merged and the live checks are read.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 card created with new_task.py --worker and closed with finish.py
- [ ] #2 Live check: queue events.jsonl has queued/merged lines for this item; the lock pid file has 5 fields during the merge; no -> Queued sync commit on main (live check)
<!-- AC:END -->
