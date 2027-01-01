---
id: TASK-75773
title: 'verifybatch1: offline and stored-log Verify checks, card batch'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T00:39:00Z'
updated_date: '2026-12-25T02:36:00Z'
labels:
  - ops
  - chore
  - lane-api
dependencies: []
priority: medium
ordinal: 69375000
card: "verifybatch1"
no_milestone: "ops Verify backlog sweep"
branch: agent/verifybatch1
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: each Done card carries a verified: line naming command or log line and tip); closed by board-drift-1229d after a git check of the merge. Earlier result: 2026-12-24 worker run, tip 8c98abb7e5: fightcheck.py regex fixed (6 ok per class); Done with verified: 320, 3870, 391, 378, 497, 4231, 10710 (stored Earned log reads) and 5600, 17300 (offline), 17800 (pagechecks x3 + delayed, live); the rest stay Verify with a note on the card (6110 25769 1817 2469 2476 5420 6850 2440 1608 8601 1732 233 4010 11400 25755 846 4910 7200 7020 8417 4163 1734 239 2420 4300 6450 1597 8560 1143 8330 and class 1 536 1960 1100 414 9610 14650 1415 18300). Not verified live: no new run was made."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "each Done card carries a verified: line naming command or log line and tip"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "backlog/tasks/"
  - "tools/uishots/fightcheck.py"
evidence: "merge 4a3bfd8005 on origin/main changed files under the card owns (git diff --name-only 4a3bfd8005^1 4a3bfd8005); drift.py code D before; board-drift-1229d"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: drift F, Verify cards older than 14 days. Done when: cheap wins first (5600, 536, 1960, 320, 17300), no card Done without verified: line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The 10 offline-checkable and 38 stored-log Verify cards from ~/.cache/tick/verify-plan-2026-12-25.md are checked; passing ones get a verified: line, failing or doubtful ones stay Verify with a note
- [x] #2 tools/uishots/fightcheck.py stale regex fixed (TASK-17300)
- [ ] #3 Live check: each Done card carries a verified: line naming command or log line and tip (live check)
<!-- AC:END -->
