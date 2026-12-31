---
id: TASK-75507
title: 'hygdocsonly: check.sh --hygiene-only --docs-only wraps the 8 Go-based lines the queue skips for docs-only diffs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T06:10:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69282000
card: "hygdocsonly"
no_milestone: "queuespeed n3 follow-up, coordinator 2026-12-23"
partial: true
partial_reason: "card only: work not started"
result: "not started: card only"
branch: agent/hygdocsonly
lane: next
verified: U
owns:
  - "tools/ci/check.sh"
  - "tools/ci/test_check_docsonly.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the queue's incremental preflight (ops repo MERGE_PF_INCR, queuespeed n3) skips 8 Go-based lines of check.sh --hygiene-only by matching their text; a flag in check.sh removes the dependency on line anchors. Done when: the flag exists with a shell test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/ci/check.sh --hygiene-only --docs-only (or HYGIENE_SKIP_GO=1) skips uilint, areas test, plandata consistency, effcfg run and test, windows-check, cfgpin and wirecheck and nothing else; shell test shows the 8 are skipped and every other check still runs
- [ ] #2 the ops repo merge.sh MERGE_PF_INCR path calls this flag instead of deleting lines by anchor (ops-repo commit by the coordinator)
<!-- AC:END -->
