---
id: TASK-75397
title: 'jnllean-lab: scenario runs set D2DCTL_JOURNAL_FULL=1, d2ddet checks CheckComparable'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T17:48:00Z'
labels:
  - d2d
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69231000
card: "jnllean-lab"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/labpatches
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a determinism run on a recorded journal pair compares without a lean/full mismatch"
owns:
  - "cmd/d2scenario/"
  - "internal/d2denv/"
  - "cmd/d2ddet/"
  - "docs/d2d-determinism.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of TASK-75363 (agent/jnllean, merge first: needs LeanRead/CheckComparable). Lab-lane files; narrow the owns to the real paths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 determinism-run and -journal in d2scenario/d2denv set D2DCTL_JOURNAL_FULL=1
- [ ] #2 d2ddet calls d2dctl.CheckComparable before a compare; docs/d2d-determinism.md has the lean-mode note
- [ ] #3 Live check: a determinism run on a recorded journal pair compares without a lean/full mismatch (live check)
<!-- AC:END -->
