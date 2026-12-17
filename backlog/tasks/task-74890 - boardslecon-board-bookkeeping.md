---
id: TASK-74890
title: 'boardslecon: SL economy true-up cards (owner priority 1)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:39:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boardslecon"
no_milestone: "board bookkeeping sweep"
branch: agent/board-slecon
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "added epic-slecon and cards sleconloot, sleconkit, sleconportal, sleconrevive, sleconclaims; merged, nothing to verify live"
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
