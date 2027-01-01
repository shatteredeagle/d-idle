---
id: TASK-76343
title: 'dtcorpus: one arm round on the logging build, collect the input corpus'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:41:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies:
  - TASK-76338
  - TASK-76339
  - TASK-76340
  - TASK-76341
priority: medium
ordinal: 69573000
card: "dtcorpus"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtcorpus
lane: next
verify_by:
  - "live-arm"
verified: U
controls: TODO
owns:
  - "docs/probes/dt-corpus.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 7 Phase 0 step 3 (arm round) and Phase 0 exit criterion 'input corpus collected'. The round needs the lab (worker host capacity check first, docs/process/worker-capacity.md). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One arm round on the build carrying all four dtlog-* changes: Barbarian and Sorceress Andariel rows and the Paladin act 1 row; run ids, pins and seeds recorded; label Earned, writes after start 0
- [ ] #2 Corpus counts recorded: safety decision records, trip input records, merc ShouldRevive records, boss-start tuples per class
- [ ] #3 Corpus location named in the file so the Phase 2 replay cards can read it
<!-- AC:END -->
