---
id: TASK-75070
title: >-
  kitbuy-gold: why a hero with gold enters the field without a mana potion
  (analysis)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:00:00Z'
updated_date: '2026-12-18T21:21:00Z'
labels:
  - bot
  - research
  - lane-ops
milestone: m-21
dependencies: []
priority: low
ordinal: 69021000
card: "kitbuygold"
branch: agent/kitbuygold
lane: next
verified: offline
owns:
  - "docs/probes/kitbuy-gold-2026-12-18.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): analysis doc only; on main, the bug it found is its own card. Original result: merged, not verified live; analysis. The hit gold is purse plus stash; 8 of 16 lines (gold >= 100, GQ1, GQ4, GS1 to GS5) are pack mana potions that never reach the belt (kit counts belt only, shop counts pack): bug, card proposed in the doc"
evidence: "bot.log greps of the lab night dirs, source read (kitgate.go, shop.go, invariants.go); docs/probes/kitbuy-gold-2026-12-18.md; cleanup 2026-12-20: docs/probes/kitbuy-gold-2026-12-18.md present on origin/main (checked 2026-12-20); merge ecf4df54a6 (agent/kitbuygold)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read-only read of GQ1 (6172) and GQ4 (6175) bot.logs, 2026-12-18 (run dir night-2026-12-18-L). field-entry-no-kit lines: 84 (GQ1) and 64 (GQ4); almost all are poverty (gold 0 to 42, 'missing=healing/mana potions 0/1'). Only 1 (GQ1) and 5 (GQ4) carry gold>=100, e.g. 'missing=mana potions 0/1 area=2 gold=488' at 09:37:38 in GQ1: a hero with gold entering the field without a mana potion. Read-only analysis: for each such line find the trip that preceded it (trip budget, chores lines) and say why the buy did not cover the kit (skipped, short, potion tier unavailable). Propose a card if it is a bug. No run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each gold>=100 field-entry-no-kit line explained with log references
<!-- AC:END -->
