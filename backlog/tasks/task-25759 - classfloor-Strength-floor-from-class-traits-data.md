---
id: TASK-25759
title: 'classfloor: Strength floor from class traits data'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T20:49:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - chore
milestone: m-21
dependencies: []
priority: medium
ordinal: 25628000
card: "classfloor"
branch: agent/classfloor
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/d2/classtraits.go"
  - "internal/d2/classtraits.json"
  - "internal/d2/classtraits_test.go"
  - "internal/leveler"
  - "cmd/d2bot/autoallocwire.go"
exclusive: []
result: "Strength floor now data (baseStr per class, starterArmorStr in classtraits.json, d2.StrFloorFor); values unchanged (golden), unknown class errors; not live"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Class Strength floors read from classtraits.json, golden values unchanged, unknown class errors
<!-- AC:END -->
