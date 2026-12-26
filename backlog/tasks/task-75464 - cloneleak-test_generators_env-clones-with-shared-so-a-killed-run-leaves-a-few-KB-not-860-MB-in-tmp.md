---
id: TASK-75464
title: 'cloneleak: test_generators_env clones with --shared so a killed run leaves a few KB, not 860 MB in /tmp'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T23:08:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: low
ordinal: 69248000
card: "cloneleak"
no_milestone: "coordinator 2026-12-22: /tmp full incident, 31 leaked 860 MB clones"
branch: agent/cloneleak
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: "test_matrix_identical clones with --shared (alternates) instead of --no-hardlinks, so a killed run leaves a small clone; python3 -I tools/ci/test_generators_env.py: 3 tests OK (51 s); not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "after merge a killed test_generators_env run leaves a /tmp/tmp*/clone of a few MB"
started: 2026-12-22
owns:
  - "tools/ci/test_generators_env.py"
exclusive: []
contracts: []
evidence: "python3 -I tools/ci/test_generators_env.py OK; merge 2d083d1160 of agent/cloneleak on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/test_generators_env.py test_matrix_identical clones with --shared (objects via alternates) instead of --no-hardlinks; the test still passes
- [ ] #2 Live check: after merge a killed test_generators_env run leaves a /tmp/tmp*/clone of a few MB (live check)
<!-- AC:END -->
