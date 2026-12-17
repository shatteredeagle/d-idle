---
id: TASK-74871
title: 'boardlanes4: lane labels on the remaining open cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:55:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boardlanes4"
no_milestone: "board bookkeeping sweep"
branch: agent/board-lanes4
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "added one lane-* label to the remaining open cards (stale In Progress included, no active branch); epics and board records (decisions, ADR, glossary) stay unlabeled by owner decision; merged, nothing to verify live"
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
