---
id: TASK-76356
title: 'dtarchtags: tag decision files in lanes.tsv, ownscheck decision: and arch-ok:'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:49:00Z'
labels:
  - bot
  - feature
  - lane-ops
dependencies:
  - TASK-76350
  - TASK-76352
  - TASK-76353
  - TASK-76354
  - TASK-76355
priority: medium
ordinal: 69583000
card: "dtarchtags"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtarchtags
lane: next
verify_by:
  - "unit-only"
verified: U
owns:
  - "tools/lanes/lanes.tsv"
  - "tools/ci/ownscheck.py"
  - "tools/ci/test_ownscheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.5 (1) and 5.4. Prior cards: TASK-76293 decappend (ownscheck exception pattern), TASK-75254 lanedec-freeze. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/lanes/lanes.tsv gets the decision area tag (third column) on every file of docs/process/decision-files.md and the four moved paths (dtmove-*) with lane hero; tools/lanes/check.py still passes
- [ ] #2 tools/ci/ownscheck.py: a branch that changes a tagged file fails without the card key decision: <name> and arch-ok: true; a test branch shows fail before and pass after; arch-ok is settable only by the architecture owner (the check names who)
- [ ] #3 Counts: tagged files per decision recorded in the result
<!-- AC:END -->
