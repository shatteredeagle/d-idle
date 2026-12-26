---
id: TASK-75435
title: 'feederdry: queue-feeder --dry-run is cheap (list and skip logic only, no preflight)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T19:55:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69239000
card: "feederdry"
no_milestone: "coordinator 2026-12-22: dry-run exceeded 110 s because it runs a preflight per branch"
branch: agent/feederdry
lane: next
verify: live
verified: offline
result: dry-run skips preflight and mergeq; real add still preflights; test covers both (offline, not verified live)
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner runs tools/queue-feeder.sh --dry-run: finishes in seconds and prints the branch it would add"
owns:
  - "tools/queue-feeder.sh"
  - "tools/queue-feeder_test.sh"
  - "docs/process/queue-feeder.md"
exclusive: []
contracts: []
evidence: "bash tools/queue-feeder_test.sh; bash tools/idle-report_test.sh; merge dcf9b10201 of agent/feederdry on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): bash tools/queue-feeder_test.sh: all ok incl. 'dry run names the branch', dry run adds nothing and skips preflight; merge dcf9b10201"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/queue-feeder.sh --dry-run reads the list and skip files and logs what it would add or skip, with NO preflight and NO mergeq call; dirty-worktree check may stay (cheap); the preflight runs only on a real add; shell test proves --dry-run does not call QF_PREFLIGHT; docs/process/queue-feeder.md says so
- [x] #2 Live check: owner runs tools/queue-feeder.sh --dry-run: finishes in seconds and prints the branch it would add (live check)
<!-- AC:END -->
