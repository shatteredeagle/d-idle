---
id: TASK-75413
title: 'alsomain: a failing hygiene check says whether it also fails on main'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T18:25:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69234000
card: "alsomain"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/alsomain
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: "check.sh runs cardstate, docs_hygiene, knobbudget, pointercount, literalcount through shared(): on failure only, rerun in a throwaway origin/main worktree and print 'also fails on main' or 'only on this branch'. Offline test only, not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "worker host: preflight a branch while main has a known-bad card and read the line"
owns:
  - "tools/ci/check.sh"
  - "tools/ci/check_alsomain_test.sh"
exclusive: []
contracts: []
evidence: "bash tools/ci/check_alsomain_test.sh; bash tools/ci/check_nogo_test.sh; merge 31a153d00d of agent/alsomain on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q3-6 (V by reading): shared-state checks fail every branch when main is wrong, with no hint it is main. Row PR-low of the Fable gap table.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check.sh --hygiene-only reruns a failing shared-state check (cardstate, docs_hygiene, knob budget, counts) on a clean origin/main checkout and prints 'also fails on main' or 'only on this branch'
- [x] #2 test with a fake failing check that fails on both and on one side
- [ ] #3 Live check: worker host: preflight a branch while main has a known-bad card and read the line (live check)
<!-- AC:END -->
