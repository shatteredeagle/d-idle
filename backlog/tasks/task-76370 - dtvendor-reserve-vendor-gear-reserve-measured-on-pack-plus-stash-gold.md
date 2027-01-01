---
id: TASK-76370
title: 'dtvendor-reserve: vendor gear reserve measured on pack plus stash gold'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76361
priority: medium
ordinal: 69597000
card: "dtvendor-reserve"
epic: epic-decisiontree
serves: "player:hero buys vendor gear once it can afford it"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtvendor-reserve
lane: later
verify_by:
  - "oracle:effcfg-golden"
  - "live-arm"
verified: U
owns:
  - "internal/leveler/shop.go"
  - "internal/town/shop.go"
  - "data/"
  - "docs/probes/dt-vendor-reserve.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Owner decision 2027-01-03: vendor reserve on pack plus stash gold. Review section 8 question 8. Prior cards: TASK-75589 slshop, TASK-75590 slshopleveler, TASK-76237 bosspurse (the boss-trip purse), TASK-76227 barbweapon. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The 10000/20000/30000 reserve exists once (delete the copy: leveler/shop.go:47 or town/shop.go:1359) and measures pack plus stash gold, in one table read by one buyer
- [ ] #2 Confirm against SoloLeveling's own gold reading before changing any number (review memory: kolbot me.gold is pack plus stash, U): the source line is cited in the result
- [ ] #3 Vendor passes and purchases before and after on an arm group (today 49 passes, 0 purchases, 49 of 49 capped to budget 0); the three inert budget knobs (bot.gearMinGold, gearBudgetPct, gearReserve) and the earlyShop block either become live or are deleted; K before and after
<!-- AC:END -->
