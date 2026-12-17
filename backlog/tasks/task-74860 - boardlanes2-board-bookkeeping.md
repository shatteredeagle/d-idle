---
id: TASK-74860
title: 'boardlanes2: lane labels on docs and research cards by topic'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:31:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "boardlanes2"
no_milestone: "board bookkeeping sweep"
branch: agent/board-lanes2
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "added one lane-* label to 85 open docs/research cards, classified by topic (decomp and board-class epics held); merged, nothing to verify live"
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
