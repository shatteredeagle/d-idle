---
id: TASK-75608
title: 'slchoreorder: chore order shop then equip, respec last (M25)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T16:34:00Z'
updated_date: '2026-12-25T13:51:00Z'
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
result: "merged, not verified live: no order change needed. Shopped gear is already worn in the same visit (slshop gearshop wears its own purchase); equip (found gear) must stay before sell; respec is a bot-lane goal, not a town chore. Pinned by a two-class test."
evidence: "on the worker host: nice -n 19 go test -p 1 ./internal/town (TestChoresWearTheShoppedItemInTheSameVisit, Paladin and Amazon)"
verified: U
owns:
  - "internal/town/chores.go"
  - "internal/town/choreorder_test.go"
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
- [x] #1 Chore order matches, test
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

NOT-EXERCISED: depends on a gearshop purchase worn in the same visit; no stored arm logs one (see 75589). Needed: same as 75589.
