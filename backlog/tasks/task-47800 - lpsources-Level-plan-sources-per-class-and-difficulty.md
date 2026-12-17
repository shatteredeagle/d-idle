---
id: TASK-47800
title: >-
  lpsources: level plan sources per class and difficulty (docs only)
status: Done
verified: offline
assignee:
  - pro-runner
created_date: '2026-12-10T12:00:00Z'
updated_date: '2026-12-10T12:00:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 478000
card: "lpsources"
branch: agent/lpsources
owns:
  - "docs/research/levelplan-sources-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only, read from code and JSON, not run live: only Paladin has an active v3 row; Barbarian, Amazon, Assassin use the martial bands (Paladin copies); Sorceress, Necromancer, Druid use caster bands; Nightmare and Hell have no per-class source. No route knob is class-keyed."
evidence: "merged to main, merge commit 815c57914 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Table class x difficulty -> source, first Act 1 windows, risk list, activation cost
<!-- AC:END -->
