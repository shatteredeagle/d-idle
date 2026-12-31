---
id: TASK-75772
title: >-
  branchrewrite: new_task --worker and finish.py rewrite branch: to the work
  branch when a worker starts
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T00:33:00Z'
updated_date: '2026-12-25T02:37:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: medium
ordinal: 69307000
card: "branchrewrite"
branch: agent/branchrewrite
no_milestone: "ops tooling fix, no initiative"
lane: next
verified: offline
result: "Done offline: new_task --worker and finish.py rewrite a non-work branch: (lane base, harness, missing) to the current agent/* branch; split-card tests added. Not verified live."
evidence: "python3 -I tools/backlog/test_new_task.py and test_finish.py ok; check.py 0 findings"
owns:
  - "tools/backlog/new_task.py"
  - "tools/backlog/finish.py"
  - "tools/backlog/test_new_task.py"
  - "tools/backlog/test_finish.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: split cards (giveupfix/mercstatsrc) carried a branch: that did not match the merging branch, so auto_done missed them. Done when: both tools write the work branch and tests prove it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A worker card whose branch: names a harness or base branch gets branch: rewritten to the work branch (agent/<name>) when the worker starts, in new_task.py --worker and finish.py
- [x] #2 Tests in test_new_task.py and test_finish.py cover the split-card case (two cards, one branch, auto_done matches both)
<!-- AC:END -->
