---
id: TASK-75410
title: >-
  startstamp: new_task.py --worker stamps started: when the card's branch is
  launched
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T18:23:00Z'
updated_date: '2026-12-22T23:17:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69233000
card: "startstamp"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/startstamp
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (next lab arm group or worker card) shows the line in its log"
verify: live
verified: offline
result: "worker cards get started: (creation day) from new_task.py; finish.py refuses a result older than it without --note; offline, not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "worker host: create a throwaway card and read the started line"
owns:
  - "tools/backlog/new_task.py"
  - "tools/backlog/finish.py"
  - "tools/backlog/test_new_task.py"
exclusive: []
contracts: []
evidence: "python3 -I tools/backlog/test_new_task.py and test_finish.py: ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Process review R1 recommendation 5 (row P-5): the standing go for night waves (owner 2026-12-22, decisions line d) needs a started stamp; V grep found none in new_task.py. Offline tool work.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a card carries a started: date written by new_task.py --worker (creation day) and finish.py refuses a result older than it without a note
- [x] #2 test in the existing new_task test file
- [ ] #3 Live check: worker host: create a throwaway card and read the started line (live check)
<!-- AC:END -->
