---
id: TASK-75370
title: 'fkrebasetests: fork rebase 20261221 test failures, root cause and patches'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T14:32:00Z'
updated_date: '2026-12-22T14:59:00Z'
labels:
  - d2d
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69226000
card: "fkrebasetests"
no_milestone: "docs note for a fork rebase round"
branch: agent/rebasetests
lane: next
verified: U
controls: "free: docs note; the cited runs are fork test differentials, not gate or baseline evidence"

owns:
  - "docs/probes/fork-rebase-20261221-tests.md"
exclusive: []
contracts: []
result: 'docs note written; test patches a29d5df66 on the private fork, rerun 0 diffs (verified live on the worker host); steps 4 and 6 run 2026-12-23: ctest 1021/1026, pad_use_d2d is a NEW rebase regression; Proving Ground no new red vs shipped binary (verified live on the worker host)'
evidence: 'input_verbs2_diff_d2d 22 steps 0 diffs, input_items_diff_d2d 19 steps 0 diffs on the 94f590c99 binary'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Docs-only note. Done when the probe doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 note written: verbs2 root cause, classification, patch commit, steps 4-6 status
<!-- AC:END -->
