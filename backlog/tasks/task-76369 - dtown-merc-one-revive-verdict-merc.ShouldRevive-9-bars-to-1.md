---
id: TASK-76369
title: 'dtown-merc: one revive verdict (merc.ShouldRevive, 9 bars to 1)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-76360
  - TASK-76340
  - TASK-76364
  - TASK-76355
priority: medium
ordinal: 69596000
card: "dtown-merc"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-merc
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/merc/"
  - "internal/combat/mercfield.go"
  - "cmd/d2bot/mercwire.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Rank 4 (37,230 gold, 12%; 99 revives that die in about 5 game minutes; 434 leave portals per arm before the guard), review 4.5: merc.ShouldRevive with one context builder (mercCtx) returning decision and need; field guard, gold farm, trip request and player button call it; e.Tune.Merc read live (delete the w.knobs snapshot and the hand-kept re-read list); unlock values only in data/unlocks/automations.json; the 5 claim predicates into mercClaimable; the 5 live bars into one verdict (P-diff over gold x price x kit x back-off x purse share; intended difference: the field guard now also sees the cap, the back-off and the purse share). One expression of 'do not spend the purse on the merc' (kit floor or purse share): architecture owner decides. One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Revive bars 9 to 1, switches 5 to 2, merc.* knobs 32 to about 15 (count before and after)
- [ ] #2 P-diff and P-replay (dtlog-merc) equal except the listed difference
- [ ] #3 Behaviour exit: merc-down leaves per game minute not above 0.022; gold spent on revive recorded
<!-- AC:END -->
