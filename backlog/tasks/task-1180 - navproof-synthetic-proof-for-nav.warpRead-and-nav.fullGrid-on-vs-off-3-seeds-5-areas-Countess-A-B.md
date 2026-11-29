---
id: TASK-1180
title: >-
  navproof: synthetic proof for nav.warpRead and nav.fullGrid (on vs off, 3
  seeds, 5 areas, Countess A/B)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:13:00Z'
updated_date: '2026-11-29T03:04:00Z'
labels:
  - docs
  - drill
milestone: m-9
dependencies: []
priority: medium
ordinal: 559000
card: "navproof"
lane: next
ship: on
evidence: lab drill A/B on 3 seeds, writes after start 0 per run
result: "Verified in the lab (builder, 72 runs, writes after start 0 in all): nav.warpRead can graduate (verdict equals off in 15 pairs, Countess GREEN 3 of 3; barracks-return red in off too, TASK-1102); nav.fullGrid cannot (Countess RED on seeds 11 and 13: whole-grid no-path refusal of the boss preset goal). Doc docs/probes/nav-pair-proof-2026-11-28.md."
owns:
  - "docs/probes/nav-pair-proof-2026-11-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Synthetic proof per ledger-review-2026-11-28 section 3.18/3.19. Done when the probe doc carries the tables and a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nav drill on vs off, 3 seeds, 5 areas, tables with writes after start per run
- [x] #2 Countess A/B on vs off
- [x] #3 verdict: can both rows graduate
<!-- AC:END -->
