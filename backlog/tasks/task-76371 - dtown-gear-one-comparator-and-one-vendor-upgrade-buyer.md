---
id: TASK-76371
title: 'dtown-gear: one comparator and one vendor-upgrade buyer'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:58:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76361
  - TASK-76370
priority: medium
ordinal: 69598000
card: "dtown-gear"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-gear
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/leveler/"
  - "internal/town/shop.go"
  - "internal/loot/"
  - "internal/items/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Rank 6, review 4.6: keep the leveler's (ChooseGearFor, leveler.Shop); the gearshop chore calls it; ShopUpgrades into the one buyer; loot.WearScore and the base-damage rules onto the one comparator (removes the shield-against-sword guard); the town requirement checker and its refusal memory into itemreq and the leveler's memory; BotDecidesGear from 20 leaf sites to the 3 entry points (settle the 11 vs 20 count in dtbudget-count); the three literals 15. Reserve table: one table, the meaning from dtvendor-reserve. One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Buy paths 5 to 3, comparators 4 to 1 plus the ammo rule, BotDecidesGear sites 20 (or the settled count) to 3, gear knobs 22 to about 15
- [ ] #2 Differential over item pairs from stored inventories and vendor stocks listing where the two scores disagree (if the logs lack stock detail, add the stock to the existing gear shop line first)
<!-- AC:END -->
