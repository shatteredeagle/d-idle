---
id: TASK-75954
title: 'supquiet: supervise.sh loop prints no job notices in the caller''s terminal'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-27T05:19:00Z'
updated_date: '2026-12-27T05:59:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69407000
card: "supquiet"
no_milestone: "ops tooling fix"
branch: agent/supquiet
lane: next
verify: live
verified: U
result: "fixed: loop sleeps go through nap() whose group redirect swallows bash's Terminated notice; test added (fails before, passes after); not verified in the owner pane"
evidence: "bash tools/lanes/supervise_test.sh (new bash -i two-lane case red on old script, ok on new)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner runs supervise.sh restart for a lane from his terminal pane and sees no Terminated sleep lines"
started: 2026-12-27
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's terminal pane fills with 'Terminated   sleep "$POLL"' lines from the run_loop sleeps (supervise.sh ~lines 232, 239) when the loop is restarted. Coordinator request 2026-12-27 (p1). Caveat: the claude child needs the pane tty, so do NOT setsid the claude launch; detach/silence only the loop's own housekeeping (sleep with 'sleep $POLL & wait $!' plus stderr silenced for the wait, or set +m in the loop subshell, or redirect). Done when a restart from an interactive bash prints no notices.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A killed or stopped loop sleep prints no 'Terminated' job notice in the caller's terminal
- [x] #2 supervise_test.sh covers start/restart from an interactive bash: no job notices on stderr/stdout
- [x] #3 claude still gets the pane tty (no setsid on the claude child); tools/preflight-local.sh clean
- [ ] #4 Live check: owner runs supervise.sh restart for a lane from his terminal pane and sees no Terminated sleep lines (live check)
<!-- AC:END -->
