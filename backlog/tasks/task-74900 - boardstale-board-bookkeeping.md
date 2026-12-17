---
id: TASK-74900
title: 'boardstale: stale In Progress claims closed or reset'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:17:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boardstale"
no_milestone: "board bookkeeping sweep"
branch: agent/board-stale
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "45 stale In Progress cards closed or reset: 24 Done, 13 Verify, 8 To Do; merged, nothing to verify live"
evidence: "python3 -I tools/backlog/check.py clean; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: bookkeeping card so the card-only board branch passes cardstate. Done when: merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the batch is merged
<!-- AC:END -->
