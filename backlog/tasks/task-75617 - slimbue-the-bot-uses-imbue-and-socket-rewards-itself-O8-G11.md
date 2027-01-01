---
id: TASK-75617
title: 'slimbue: the bot uses imbue and socket rewards itself (O8, G11)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:38:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69338000
card: "slimbue"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slimbue
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/town/imbue.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 4 O8, section 2.2 G11.
Owner decision 2026-12-23 item 4: ALIGN. Bot-decided gear uses the imbue and socket rewards (TownOverrides.js:1019-1023, 1116-1117) instead of waiting for the player's pick; the player keeps the choice for human players (gear policy of gsdefault).
Done when: bot imbue path plus test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Bot imbue and socket path, human path unchanged, two-class test
<!-- AC:END -->
