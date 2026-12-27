---
id: TASK-75618
title: 'slgamble: gambling by gold threshold as SoloLeveling (O10, G10)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:39:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: low
ordinal: 69339000
card: "slgamble"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slgamble
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/town/gamble.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 3. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 4 O10, section 2.2 G10.
Owner decision 2026-12-23 item 4: ALIGN. Gamble from 1 250 000 gold down to 750 000 (Town.gamble, TownOverrides.js:909-1008). Reverses the F8 drop of gambling as a sink (decisions.md); value none before high gold.
Done when: gamble path plus test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Gamble path with the SoloLeveling gold thresholds, test
<!-- AC:END -->
