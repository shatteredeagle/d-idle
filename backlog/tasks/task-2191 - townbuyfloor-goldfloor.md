---
id: TASK-2191
title: >-
  townbuyfloor: goldfloor: poor-mode gold line and sell value per difficulty as
  data
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T22:00:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 2191000
card: "townbuyfloor"
no_milestone: "owner priority 2026-12-05: implement the research strategies"
branch: agent/townbuy
lane: now
verified: offline
owns:
  - "internal/loot/goldfloor.go"
  - "internal/loot/goldfloor.json"
  - "internal/loot/loot.go"
  - "internal/loot/poor_test.go"
result: "Ships ON. goldfloor.json raises the poor line and sell value for Nightmare (1000, 60) and Hell (3000, 150), numbers U; Normal is the knob values (300, 20), so the Andariel gate cell is unchanged by construction. Offline tests pass (loot). Pack pressure guard already existed. Not verified live."
exclusive: []
contracts: []
evidence: "merged to origin/main in 14b37e0c0 (agent/townbuy); internal/loot/poor_test.go"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling takes sellable items below a gold floor (PickitOverrides lines 103-111); our poor mode already took junk gear below loot.poorGoldBelow with a free-cell guard (pickup.go FreeCellsKeep, sellKeepExtra) but one flat line for every difficulty. Done when: the floor comes per difficulty from data, Normal unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Same item judged differently below and above the floor (test)
- [x] #2 Pack pressure keeps room for potions (existing FreeCellsKeep guard, read, not changed)
- [x] #3 Floor per difficulty from goldfloor.json; Normal rows absent so the knobs rule
<!-- AC:END -->
