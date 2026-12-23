---
id: TASK-75604
title: 'slresupkeep: resist potion upkeep in town (M19)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:32:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69325000
card: "slresupkeep"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slresupkeep
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/town/chores.go"
  - "internal/supply/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.3 T7, M19.
Align: buy and drink 10 thawing or antidote when cold or poison resist is under 75 and gold over 10 000, refreshed when under 5 minutes of the old dose is left (TownOverrides.js:786-795).
Done when: chore plus two-class test (Paladin cold, Sorceress poison).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Resist upkeep chore with the 75 / 10 000 / 5 min rule, two-class test
<!-- AC:END -->
