---
id: TASK-1156
title: 'legitfacts: verify quest-reward and gold constants for the legit engine'
status: Done
assignee:
  - live-agent
created_date: '2026-11-28T18:37:00Z'
updated_date: '2026-11-28T19:08:00Z'
labels:
  - bot
  - research
milestone: m-11
dependencies: []
priority: medium
ordinal: 546000
card: "legitfacts"
lane: next
owns:
  - "data/legit/"
  - "docs/legit.md"
  - "docs/plan/data/quest-points.json"
  - "internal/plandata/quest-points.json"
exclusive: []
contracts: []
result: "data/legit/facts.json: quest rewards (Den +1 skill, Radament +1 skill via the book, Lam Esen +5 stat, Izual +2 skill, Golden Bird +20 life) once per difficulty, purse cap 10000 x level, stash cap 2,500,000, Rite gate 20/40/60, all V from the d2d fork source with own summaries; Anya scroll S; reward-bit meaning U. quest-points.json said normal-only for Den, Lam Esen, Golden Bird: fixed to all (both copies). Offline, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Consumer: legitcore. Phase 1 card 1 of docs/design/legit-hero-generator-2026-11-28.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/legit/facts.json lists quest rewards per quest and difficulty, purse and stash caps and the Ancients gate, each tagged V/S/U with an own-words source
- [x] #2 quest-points.json vs data/heroes/rules.json disagreement settled with evidence
<!-- AC:END -->
