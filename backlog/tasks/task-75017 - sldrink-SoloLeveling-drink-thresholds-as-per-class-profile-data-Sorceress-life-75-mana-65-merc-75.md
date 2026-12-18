---
id: TASK-75017
title: 'sldrink: SoloLeveling drink thresholds as per-class profile data (Sorceress life 75, mana 65, merc 75)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T03:53:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-17
dependencies: []
priority: high
ordinal: 68995000
card: "sldrink"
branch: agent/sldrink
lane: next
verified: U
owns:
  - "internal/env"
  - "internal/combat"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SL Sorceress config: UseHP 75, UseMP 65, UseMercHP 75, LifeChicken 10. Ours: combat.drinkLifePct 55, combat.drinkManaPct 25 (range 5..60, so 65 is out of range).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Per-class drink fields in profile data, default = today's values for every other profile; Sorceress start build 75/65/merc 75
- [ ] #2 Two-class test (Sorceress plus Paladin unchanged); knob names listed in result
- [ ] #3 result says merged, not verified live; live check named
<!-- AC:END -->
