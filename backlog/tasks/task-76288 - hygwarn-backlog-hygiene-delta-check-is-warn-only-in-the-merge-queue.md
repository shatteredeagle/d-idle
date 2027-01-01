---
id: TASK-76288
title: 'hygwarn: backlog hygiene delta check is warn-only in the merge queue'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T17:56:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69561000
card: "hygwarn"
serves: "infra"
no_milestone: "owner decision 2027-01-01, merge-queue friction"
branch: agent/hygwarn
lane: next
ship: on
evidence: "python3 -I tools/backlog/test_hygiene.py (25 ok, new test_worse_metric_warns_and_exits_0_unless_strict); tools/preflight-local.sh"
verified: U
result: "hygiene.py --check is warn-only by default (WARN line, exit 0); HYGIENE_STRICT=1 or --strict restores exit 1. tools/preflight-fold.sh (owns widened, coordinator OK) now prints the WORSE/WARN lines on exit 0. Mergeq and auto_done.py in the ops repo do not set HYGIENE_STRICT (grep); auto_done.hygiene_rises keys on a non-zero exit, so it now reports no rises. Not verified in a live queue run."
owns:
  - "tools/ci/check.sh"
  - "tools/backlog/hygiene.py"
  - "tools/backlog/test_hygiene.py"
  - "docs/process/backlog-hygiene.md"
  - "tools/preflight-fold.sh"
  - "tools/preflight-fold_test.sh"
exclusive: []
contracts: []
updated_date: '2027-01-01 18:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2027-01-01 (via didle-coordinator): 18 of 71 merge-queue failures were the backlog hygiene delta gate. Make it warn-only (the warn-only workflow hygiene-baseline.yml already exists). Keep the other hygiene checks blocking. Do not touch .github/workflows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hygiene.py --check --vs origin/main in tools/ci/check.sh and the merge-queue preflight prints WARN and exits 0 when a metric is worse than origin/main; HYGIENE_STRICT=1 restores the blocking exit 1
- [x] #2 Test proves both modes (worse metric: warn exit 0 by default, exit 1 with HYGIENE_STRICT=1); docs/process/backlog-hygiene.md says so
- [x] #3 tools/preflight-local.sh clean
<!-- AC:END -->
