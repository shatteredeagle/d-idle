---
id: TASK-75231
title: 'bclean-todo1: backlog cleanup shard todo1 (93 cards)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:37:00Z'
updated_date: '2026-12-21T03:46:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69104000
card: "bcleantodo1"
branch: agent/bclean-todo1
lane: next
verified: offline
owns:
  - "backlog/tasks/"
  - "docs/probes/backlog-cleanup-todo1-2026-12-20.md"
exclusive: []
contracts: []
result: "All 93 cards of shard todo1 examined; reason on each card. 23 Done (16 obsolete or superseded with a named commit or doc, 7 finished on offline or live evidence), 23 Deferred with unpark conditions, 47 kept To Do (lanes, deps and lane_note trued). Chain root town5 (TASK-757) alive, dependents re-pointed. Docs and card edits only, nothing run live."
evidence: "docs/probes/backlog-cleanup-todo1-2026-12-20.md; python3 -I tools/backlog/check.py (0 findings); python3 -I ui/tools/wirecheck.py (for TASK-74781)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Backlog cleanup of shard todo1 (93 To Do cards, coordinator RULES 2026-12-20): every card examined, decided and the reason recorded on the card; running table in docs/probes/backlog-cleanup-todo1-2026-12-20.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every card of the shard examined with a recorded outcome
<!-- AC:END -->
