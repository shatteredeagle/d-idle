---
id: TASK-75608
title: 'slchoreorder: chore order shop then equip, respec last (M25)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:34:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75589
priority: medium
ordinal: 69329000
card: "slchoreorder"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slchoreorder
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/town/chores.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.3 T1, M25.
Align: SoloLeveling's chore order (TownOverrides.js:156-191): heal, identify, sell, tome, potions, shop, keys, repair, revive merc, cube, runewords, equip, charms, merc equip, stash, respec. Ours equips before shopping, so a shopped item waits a visit.
Done when: order matches, test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Chore order matches, test
<!-- AC:END -->
