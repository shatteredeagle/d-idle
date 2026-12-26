---
id: TASK-75368
title: >-
  hygexempt: verify_all_ticked exempts play-change Verify cards that carry a
  live-checks row
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T14:24:00Z'
updated_date: '2026-12-22T17:41:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69226000
card: "hygexempt"
no_milestone: "board follow-up of the live-checks policy TASK-75325 (owner decision 2026-12-21); no initiative of its own"
branch: agent/hygexempt
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: U
result: "merged, not verified live: verify_all_ticked skips a Verify card with an open docs/live-checks.md row (label TASK-n card); 3 cases tested"
evidence: "python3 -I tools/backlog/test_hygiene.py: 23 tests OK"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "after the ops merge, a play-change merge leaves a Verify card with a docs/live-checks.md row and the hygiene delta gate does not skip its flip"
owns:
  - "tools/backlog/hygiene.py"
  - "tools/backlog/test_hygiene.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Policy TASK-75325: all-ticked play-change merges stay Verify with a live-checks row (auto_done.py, ops repo branch agent/livepolicy). verify_all_ticked (tools/backlog/hygiene.py ~line 120) counts every all-ticked Verify card, so AUTO_DONE_HYGIENE=1 would skip those flips. Exempt a card whose row exists in docs/live-checks.md. Done when the delta gate passes a play-change Verify flip.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hygiene.py verify_all_ticked skips a Verify card whose docs/live-checks.md has an open row for it (label TASK-n card); tests in test_hygiene.py cover with and without the row
- [ ] #2 Live check: after the ops merge, a play-change merge leaves a Verify card with a docs/live-checks.md row and the hygiene delta gate does not skip its flip (live check)
<!-- AC:END -->
