---
id: TASK-76365
title: 'dttrip-rule: trip rule from the 2026-12-17 rule, replay plus one arm group'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:55:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies:
  - TASK-76339
  - TASK-76343
  - TASK-76345
priority: medium
ordinal: 69592000
card: "dttrip-rule"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dttrip-rule
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
controls: TODO
owns:
  - "internal/resource/"
  - "internal/town/"
  - "docs/probes/dt-trip-rule.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Owner decision 2027-01-03: the trip rule starts from the 2026-12-17 rule (9 of the 14 readers already apply it). Review section 8 question 5 and X3 (the rule is read by 9 sites and ignored by the three paths that start most trips). Prior cards: TASK-74998 beltroad, TASK-74882 sleconloot, TASK-75746 kitrelaxlog, TASK-75766 supplyknob. Feeds dtown-trip. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Logged trip inputs (dtlog-trip corpus) are replayed through both candidates: the 2026-12-17 rule (trip only on an empty belt with gold above 500 and a tome, town.beltTrigger 1) and the current count paths; number of trips each would start per 100 game minutes recorded
- [ ] #2 One arm group (at least 5 arms per class) on the winning rule against dtbaseline: entries per game minute, zero-spend share, guard entries followed by an entry
- [ ] #3 Half state removed: the count paths that ignore beltTrigger (P1, P5, parts of P2) deleted or beltTrigger and its knobs (town.tripMinHPPotions, tripMinMPPotions, tripBeltColumnPct, dark town.classSupply rows) deleted; K before and after
<!-- AC:END -->
