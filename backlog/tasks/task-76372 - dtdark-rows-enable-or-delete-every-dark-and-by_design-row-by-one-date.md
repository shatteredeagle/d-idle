---
id: TASK-76372
title: 'dtdark-rows: enable or delete every dark and by_design row by one date'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:59:00Z'
labels:
  - bot
  - chore
  - lane-ops
dependencies:
  - TASK-76359
  - TASK-76360
  - TASK-76349
priority: medium
ordinal: 69599000
card: "dtdark-rows"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdark-rows
lane: later
verify_by:
  - "oracle:effcfg-golden"
  - "owner"
verified: U
owns:
  - "data/darklaunch/"
  - "docs/probes/dt-dark-rows.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.2 rule 5 and 8 question 4. Prior cards: TASK-76077 darkcap2, TASK-75260 darkrows, TASK-74792 dlnodates, TASK-74770 dlcards, TASK-75223 bcleandeferreddark (78 cards). Each deletion needs its proof: P-dead, or the replay for the cast-guard choice. The ledger lists by_design: bot.arbiterControl, arbiterFamilies, castGuardMode, monDmgPct, leaveTime, respec.driver, ladder.enabled, quests.autoAll and others; rows that are permanent player options are converted to default-on with no row. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every ledger row with status dark or by_design (31 today; 13 dark, 18 by_design) is enabled or its code deleted by ONE date named in the card (the date is set by the coordinator; the owner decision of 2027-01-03 gives none): no extension, no third state; L counter 31 to at most 5, each remaining row with a date
- [ ] #2 Owner picks from review 8 question 4 applied or re-confirmed: delete the arbiter control path with its 5 knobs and internal/arbiter (no commit since 2026-11-28); delete the checkpoint feature (9 knobs); delete castGuardMode 1 and 2; delete the paid-hire stack (with dtdead-m4); combat.leaveTime deleted unless one arm group is scheduled before the date; choose cast-guard mode 0 or mode 3 by replaying the logged inputs through both plus one arm group, delete the loser; keep respec.driver or the plan switch, not both
- [ ] #3 Arm overrides that pin the current default 522 to 0; K and L before and after
<!-- AC:END -->
