---
id: TASK-74488
title: 'laneq: merge queue: a ui-only class and a per-lane red hold (ops repo)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T19:47:00Z'
updated_date: '2026-12-25T05:09:00Z'
labels:
  - ops
  - research
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74504
priority: low
ordinal: 68788000
card: "laneq"
branch: agent/laneq
lane: later
verified: U
owns:
  - "docs/process/lane-queue-plan.md"
exclusive: []
contracts: []
result: "plan written (docs/process/lane-queue-plan.md) and implemented in the ops repo on agent/laneq-ops behind MERGEQ_LANEQ=1, default OFF; offline tests only, not verified live, queue untouched. Entry criteria (ui pilot go, ui job green two weeks, promoted to required) are NOT met: the flag stays off until they are, the owner merges the ops branch by hand"
evidence: "ops repo: cd tools/tests && python3 -I test_laneq.py (9 tests), test_merge_classify.py, test_mergeq.py, test_ops3.py, test_ops4.py"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: placeholder. The queue is serial and a red main holds every entry; with lanes a red ui job should not hold a bot merge, and a ui-only branch should run the ui gates instead of the whole-repo Go gates. The queue lives in the private ops repo, so this card only writes the plan; the change itself is an ops card. Consumer: the ops card that changes merge_classify and red_hold. ENTRY CRITERIA (do not start before all hold): the ui pilot record (card uipilot) says go; the ui job has been green for two weeks and the owner promoted it to required. Step: the plan doc with the classify rule, the hold rule and the tests. Rollback: git revert of the merge commit; nothing else depends on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The plan names the classify rule for ui-only diffs and the gate command the worker runs for them
- [x] #2 It says which red verdicts hold which lanes and how the fix-red lane behaves per lane
<!-- AC:END -->
