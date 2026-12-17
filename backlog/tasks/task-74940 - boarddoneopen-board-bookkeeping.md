---
id: TASK-74940
title: 'boarddoneopen: Done cards with open boxes reconciled'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:18:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boarddoneopen"
no_milestone: "board bookkeeping sweep"
branch: agent/board-doneopen
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "114 of 201 Done cards with an open acceptance box edited: 110 moved Done to Verify (live check still open), 1 note on TASK-1213, 4 self-evident DoD boxes ticked; 31 left Done as accepted by the ADR 0031 synthetic proof sweep, 59 left for the lanes; no AC box deleted; merged, nothing to verify live"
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
