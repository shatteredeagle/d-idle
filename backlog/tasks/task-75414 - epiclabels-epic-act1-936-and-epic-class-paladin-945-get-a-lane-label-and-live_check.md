---
id: TASK-75414
title: 'epiclabels: epic-act1 (936) and epic-class-paladin (945) get a lane-* label and live_check'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T18:25:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69232000
card: "epiclabels"
no_milestone: "coordinator ready list 2026-12-22"
branch: agent/epics
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "hygiene.py scheme metric no longer lists TASK-936/945 after merge"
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
- [ ] #1 TASK-936 and TASK-945 carry a lane-* label (decide from their owns) and a live_check line; check.py clean
- [ ] #2 Live check: hygiene.py scheme metric no longer lists TASK-936/945 after merge (live check)
<!-- AC:END -->
