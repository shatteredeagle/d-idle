---
id: TASK-76367
title: 'dtown-survival: one survival verdict (Fighter.safety owner, rewrite stages to 0)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76366
  - TASK-76338
  - TASK-76357
  - TASK-76359
  - TASK-76352
  - TASK-76353
priority: medium
ordinal: 69594000
card: "dtown-survival"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-survival
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/combat/"
  - "internal/resource/"
  - "internal/boss/"
  - "internal/bot/loop.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Rank 2 and 5, execution step 2c (review 4.3): Fighter.safety is the only producer of drink, step-away, portal and leave verdicts; decideBase takes feasibility as input and returns the verdict with its rule id; guard and fight loop call the same function. One survival row per class plus one overlay per mode; the 32 drink rows merge into class rows (no behaviour change, 75 already live for 32 of 32), the 4 Barbarian safety rows into the class row (makes the hardcore 45 against 80 conflict an explicit cell for the owner). Delete leaveFall, meleeCastGuard, softNoLeave as separate stages, the 6 log re-derivations (539 lines), castBlocked/exposedCast/castRefused into one predicate, the chicken-line writers (14 readers to 1 resolver). Baseline: 613 guard portal entries, 532 game minutes (9.2%), 27% thrash; deaths per 100 game minutes Sorceress 2.1, Barbarian att4 0.74. The staged override is the separate card dtstaged-ladder. One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Leave emit sites / trees 43 / 5 to at most 18 / 1; rewrite stages after the base verdict 18 to 0; cast-guard predicates 6 to 1; chicken-line readers 14 to 1 resolver; drink-line definition sites 80 to at most 9
- [ ] #2 P-replay on dtlog-safety records (verdict on every record equals the logged verdict except listed classes) and P-golden for values; P-diff on Decide over 10 life values plus and minus 1, belt states, crowd counts plus and minus 1
- [ ] #3 Behaviour exit: guard entries followed by an entry before a kill at most 10%, deaths per 100 game minutes not above baseline (stop and revert at 25% above)
- [ ] #4 Before touching the out-of-mana retreat, write down why 53% of Sorceress fights read PackDanger 2 (measurement, not deletion)
<!-- AC:END -->
