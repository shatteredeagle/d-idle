---
id: TASK-74976
title: 'boardsrcards: scenario runner epic and phase cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T17:37:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boardsrcards"
no_milestone: "board bookkeeping sweep"
branch: agent/board-srcards
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "epic-scenariorunner and 7 phase cards filed; merged, nothing to verify live"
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
