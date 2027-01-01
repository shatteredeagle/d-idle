---
id: TASK-76373
title: 'dtown-build: one table answer and one spend executor'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T22:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-76363
  - TASK-76372
priority: medium
ordinal: 69600000
card: "dtown-build"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-build
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/leveler/"
  - "internal/plandata/build-catalog.json"
  - "internal/bot/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Rank 7, review 4.7: one 'the hero's table' answer reading the desk's stored plan, then the catalogue class default; the 9 SelectBuild/ResolveBuild callers use it; the desk is the one spend executor; skilltree.CanAdd stays the one legality rule; the leveler's spend path into the desk, which deletes the gate with its 5 inputs and resource.pointsDecisions; the three encodings of the auto-spend switch into one. Measured: 27 of 194 runs with fighter and desk on different tables. Owner-gated: respec mechanism (dtdark-rows). One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Table-choice sites 11 to 1, spend executors 2 to 1, game-rule copies 8 to 1, default registries 6 to 1
- [ ] #2 P-diff: for every table and every level, the plan from both executors on the same hero equal except listed differences
<!-- AC:END -->
