---
id: TASK-74920
title: 'boardclose: merged cards closed (Done) or moved to Verify'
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
card: "boardclose"
no_milestone: "board bookkeeping sweep"
branch: agent/board-close
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "103 merged cards from the drift A/D list set to Done (45) or Verify (58) from card text and git; no new runs; merged, nothing to verify live"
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
