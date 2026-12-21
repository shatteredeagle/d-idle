---
id: TASK-312
title: >-
  queuespeed: implement the safe merge-queue speedups from the 2026-11-11
  profile (stale red hold, electron workflow, auto-Done head, gate trims)
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-11T17:14:00Z'
updated_date: '2026-11-27T02:03:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 215000
card: "queuespeed"
owns:
  - "docs/process/queuespeed.md"
exclusive: []
contracts: []
result: "Steps 1 to 3 implemented in the ops repo (tools/mergeq.py, branch queuespeed of the ops repo; tests in tools/tests/test_mergeq.py against a scratch bare repo with fake runs), MERGE_TIMINGS=1 set in the worker env file; NOT deployed or verified live until the worker restarts on an empty queue. Step 4 (timings read after 24 h) and gate trims stay open. closecards3 Remaining (not live): #4 open, needs a day of MERGE_TIMINGS data. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Measure with MERGE_TIMINGS=1 for a day, then decide gate trims (a, b, e). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, needs-triage: ops-repo card (tools/mergeq.py): was MERGE_TIMINGS=1 collected for a day and were gate trims a, b, e decided? The profile doc (docs/research/merge-queue-profile-2026-11-11.md) says the phase split is unmeasured; the queue log is outside this repo and I could not read it"
lane: "later"
live_check: "read result.timings of the last 24 h of queue items (tools/ops.sh run mergeq.sh list), decide trims a, b, e, record in docs/research/merge-queue-profile-2026-11-11.md"
lane_note: "needs-triage: ops-repo card (tools/mergeq.py): was MERGE_TIMINGS=1 collected for a day and were gate trims a, b, e decided? The profile doc (docs/research/merge-queue-profile-2026-11-11.md) says the phase split is unmeasured; the queue log is outside this repo and I could not read it"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Consumer of docs/research/merge-queue-profile-2026-11-11.md. Done when the ordered plan steps 1 to 4 are in and the median gap between queued items is under 90 s.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stale red hold cleared and red_hold made self-healing (ops repo, tools/mergeq.py)
- [x] #2 Only the ci workflow of main holds the queue; desktop-electron reported, not blocking
- [x] #3 Auto-Done follow-up push counted as an in-flight head or folded into the next merge
- [ ] #4 Measure with MERGE_TIMINGS=1 for a day, then decide gate trims (a, b, e)
<!-- AC:END -->
