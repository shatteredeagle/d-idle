---
id: TASK-75326
title: 'lockcap: age cap and needs-you line for an unjudgeable merge lock'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T20:15:00Z'
updated_date: '2026-12-22T02:10:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69195000
card: "lockcap"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/lockcap
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: a merge lock older than the cap with an unjudgeable owner produces one needs-you line naming owner); closed by board-drift-1229d after a git check of the merge. Earlier result: design note and exact patch spec for mergeq.py (private ops repo, not applied) with 8 test cases; live check open"
evidence: "merge 0c6d1dca6e on origin/main changed files under the card owns (git diff --name-only 0c6d1dca6e^1 0c6d1dca6e); drift.py code D before; board-drift-1229d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a merge lock older than the cap with an unjudgeable owner produces one needs-you line naming owner text, pid and pgid members, within one worker cycle"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/process/mergeq-lock-age-cap-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A merge lock the worker cannot judge stays forever with no alert (REVIEW-procq-2 finding 4, LOW-MEDIUM; mergeq.py lock_owner_dead 279-295). The worker only prints 'merge lock held' in list. Proposed: when the lock dir mtime is older than the cap (45 min) and the lock is not cleared, log once and file a needs-you line with the owner text, the pid, the pgid members and the manual step (check the members are empty, then remove the lock dir). Metric: hours a stuck lock stays unnoticed (unbounded today, at most the cap plus one cycle after). The code lives in the private ops repo, so this card is the design note and the patch spec; the coordinator applies it. Review at 14 days.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design note: lock states the worker cannot judge (legacy lock without pid file, foreign namespace or host, unreadable /proc, dead owner with lingering pgid member), age cap (45 min, tunable), once-only log
- [x] #2 Exact patch spec for mergeq.py lock_owner_dead and the needs-you line (private ops repo; not applied here), with the test cases to add
- [ ] #3 Live check: a merge lock older than the cap with an unjudgeable owner produces one needs-you line naming owner text, pid and pgid members, within one worker cycle (live check)
<!-- AC:END -->
