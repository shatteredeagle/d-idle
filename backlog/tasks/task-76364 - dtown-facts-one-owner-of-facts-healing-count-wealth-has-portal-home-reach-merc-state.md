---
id: TASK-76364
title: 'dtown-facts: one owner of facts (healing count, wealth, has-portal, home reach, merc state)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:54:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76357
  - TASK-76358
  - TASK-76359
  - TASK-76360
  - TASK-76343
priority: medium
ordinal: 69591000
card: "dtown-facts"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-facts
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/resource/"
  - "internal/town/"
  - "internal/combat/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Execution step 2a. Today: 9 definitions of healing potions, 6 gold bases, 5 derivations of HasPortal, 12 crowd counts, 8 home-reach area sets, 8 merc-alive readers (V M1 O12 O4, M2 5 6, M4 4). Target one healing count (supply.CountOf), one wealth function, one has-portal, one home-reach data table read by decision and executor, one merc state. P-golden over logged hero states shows where the old definitions differ; each difference is a decision for the architecture owner. One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Healing definitions 9 to 1, gold bases 6 to 1, home-reach sets 8 to 1 (counts before and after)
- [ ] #2 P-golden over logged hero states: the list of differences between old definitions, each with an architecture-owner decision
- [ ] #3 Old definitions deleted in the same merge; deaths per 100 game minutes not above baseline (dtbaseline)
<!-- AC:END -->
