---
id: TASK-27351
title: 'cardclose: close 100 stale Proposed cards (work merged)'
status: Done
assignee:
  - user
created_date: '2026-12-10T13:36:00Z'
updated_date: '2026-12-10T14:02:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 26601000
card: "cardclose"
no_milestone: "housekeeping"
branch: agent/cardclose
lane: next
verified: U
result: "closed 100 stale Proposed cards, each verified by all boxes ticked or a cited merge hash on origin/main. Left Proposed: TASK-108 and 115 (deferred, not done), 1627 (one box open), 9504 (never run). Offline, no live check."
evidence: "git merge-base --is-ancestor on each cited hash, box counts per card"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Triage doc docs/research/proposed-cards-triage-2026-12-10.md; each card verified by ticked boxes or cited merge hash on origin/main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 100 verified stale cards moved to Done
<!-- AC:END -->
