---
id: TASK-74895
title: 'boarddecomp2: decomp standing mode cards and decision line'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:02:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boarddecomp2"
no_milestone: "board bookkeeping sweep"
branch: agent/board-decomp2
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "added the standing-go decision line and cards decompstanding and agentspr; merged, nothing to verify live"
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
