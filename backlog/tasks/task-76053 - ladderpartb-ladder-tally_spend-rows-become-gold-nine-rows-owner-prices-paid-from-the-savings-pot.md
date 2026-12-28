---
id: TASK-76053
title: 'ladderpartb: ladder tally_spend rows become gold (nine rows, owner prices) paid from the savings pot'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T03:29:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69465000
card: "ladderpartb"
serves: "player:unlock ladder"
branch: agent/ladderpartb
lane: next
verified: U
partial: true
partial_reason: "card only: not started, filed in order after ladderpayer"
result: "card only, nothing built; ADR 0046 says twelve rows, the ladder has nine tally_spend rows; not verified live"
evidence: "coordinator relay 2026-12-27, owner popup confirming the nine gold prices"
owns:
  - "data/unlocks/ladder.json"
  - "internal/unlock"
  - "docs/unlock-ladder.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 part B, owner pricing 2026-12-27. Order after ladderspend, savingspot, ladderpayer. Tally retirement is a separate later card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the nine tally_spend rows price in gold (owner 2026-12-27): repair_break 220, orderqueue2 220, senses_loot 290, repair_hour 360, alerts 430, repair_half 500, orderqueue3 540, senses_danger 570, worthmaking 860; trigger kind renamed, tests with two heroes
- [ ] #2 /api/unlocks/buy pays from the savings pot (savingspot TASK-76049 first) with lane-api; the ADR 0046 text says twelve rows, it is nine
<!-- AC:END -->
