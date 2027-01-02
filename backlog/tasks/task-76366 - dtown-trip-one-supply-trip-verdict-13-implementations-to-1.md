---
id: TASK-76366
title: 'dtown-trip: one supply-trip verdict (13 implementations to 1)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76364
  - TASK-76365
  - TASK-76339
  - TASK-76354
priority: medium
ordinal: 69593000
card: "dtown-trip"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-trip
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/resource/"
  - "internal/town/"
  - "internal/bot/choresdue.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Rank 3, execution step 2b (review 4.4). One pure function (facts, policy) -> go or no, reason (enum), emergency, called by the guard tick, the chore step, rest, the board restock and the task-layer chores insert; one supply policy row per class (count that triggers, kit that is bought, gold that makes a visit worth it); shop buys to the same row. Merge 9 healing counts, 6 gold bases, the three last-visit-bought-nothing memories, the 8 home-reach sets, the five poor-hero machines into the recovery state; the mana trip reason aligned with ManaBuyFor. Baseline: 582 town_trip entries, 402 game minutes (6.9%), 43% of finished trips spent 0 gold, 80 recovery cycles and 42 poverty flips in 22.5 virtual hours. Trip rule content comes from dttrip-rule. One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Trip implementations 13 to 1, latches 13 to at most 4, healing definitions 9 to 1, gold bases 6 to 1, area sets 8 to 1
- [ ] #2 P-replay on dtlog-trip records: the new function returns the logged verdict on every record except a listed class; unexplained disagreement above about 1% stops the merge
- [ ] #3 Behaviour exit, at least 5 arms per class against dtbaseline: town entries per game minute at most 0.23, finished trips with 0 gold at most 15%, recovery cycles at most 20 per 22.5 virtual hours
- [ ] #4 Potion-count knobs that default to the same number (resource.tripHPMin, bot.resupplyPotions, town.tripMinHPPotions, resource.recoveryPotionFloor) collapse into the policy row; K before and after
<!-- AC:END -->
