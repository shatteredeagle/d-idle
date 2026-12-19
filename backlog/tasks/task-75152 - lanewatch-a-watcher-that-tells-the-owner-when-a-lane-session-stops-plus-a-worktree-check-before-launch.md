---
id: TASK-75152
title: 'lanewatch: a watcher that tells the owner when a lane session stops, plus a worktree check before launch'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T19:49:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 69076000
card: "lanewatch"
branch: agent/lanewatch
lane: next
verified: U
owns:
  - "tools/lanes/lanewatch.sh"
  - "tools/lanes/lanewatch_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-ops (stopped 2026-12-19 10:38 EST) and lane-decomp (2026-12-18 09:14 EST) died the same way: claude exited at once on every launch (about every 40 s), the supervisor hit its limit of 3 restarts per hour and wrote STOPPED to the lane handoff file, and nobody was told for hours; the lane worktrees (~/code/d2lod-wt/lane-ops, lane-decomp) no longer exist, so claude had no directory to start in (U: why the worktrees vanished). Today only the coordinator tick reads supervise.sh status.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/lanes/lanewatch.sh reads supervise.sh status and the lane handoff files; for a lane with no running loop or a STOPPED line it writes one line (lane, since when, the reason) to docs/needs-you.md or the owner's notification channel and does not repeat it until the state changes; tested against fake status output
- [ ] #2 a user timer (like the existing merge-queue watchdog, every 5 minutes) runs it; the unit is documented in docs/process/lane-supervisor.md by the lanetag follow-up or a note in the card result
- [ ] #3 follow-up card text (not code here, supervise.sh is owned by lanetag and laneworker): supervise.sh refuses to launch when the lane worktree does not exist and says 'worktree missing' in the STOPPED line
<!-- AC:END -->
