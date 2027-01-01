---
id: TASK-76374
title: 'dtstaged-ladder: the survival ladder stays on during a staged boss fight'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T22:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76367
  - TASK-76353
priority: medium
ordinal: 69601000
card: "dtstaged-ladder"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtstaged-ladder
lane: later
verify_by:
  - "live-arm"
verified: U
owns:
  - "internal/combat/"
  - "internal/boss/"
  - "internal/bot/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section X5 and 8 question 6. Co-occurrence, not cause (U): the hero may simply arrive too weak. Prior cards: TASK-75034 portalgate, TASK-74551 stageportal. Depends on the survival owner function. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Owner decision 2027-01-03 implemented: while a boss staging portal is open the ladder stays on and reads the encounter row; the staged flag clears when no boss run is live; the runtime write of the chicken line in BossSurvival is deleted; the two staged predicates (f.staged and f.staged && Boss.Behaviour != 0) become one
- [ ] #2 Boss runner's own copy of the softcore reflex and its life lines (chicken 12, escape 25 or 30, drink 40 to 60) removed in favour of the encounter row; counts of deleted sites before and after
- [ ] #3 Judged on deaths by gate with revert as the fallback: Catacombs 4 deaths at gate=staged (21 of 22 today) and deaths per 100 game minutes not above baseline on at least 5 arms per class; a stated pre-written stop rule
<!-- AC:END -->


## Superseded (coordinator, 2027-01-03)
This card duplicates TASK-76348 (stagedladder, agent/stagedladder, lane-hero, already built and in preflight: SetStaged takes the chicken line, 9 staged paths to 0). Keep this card only as the Phase 3 pointer: close it as done when TASK-76348 merges and the re-run (att5) shows deaths by gate. Do not build it separately.
