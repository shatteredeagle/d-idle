---
id: TASK-76350
title: 'dtcharter: architecture owner charter and the decision-file tag list'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T21:44:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69577000
card: "dtcharter"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtcharter
lane: now
verify_by:
  - "none"
verified: U
owns:
  - "docs/process/architecture-owner.md"
  - "docs/process/decision-files.md"
exclusive: []
contracts: []
result: "docs only: the charter (docs/process/architecture-owner.md) and the decision-file tag list (docs/process/decision-files.md); no code, not verified live (verified: U)"
evidence: "tools/preflight-local.sh on the committed tree; lanes per python3 -I tools/lanes/check.py --lane-of"
updated_date: '2027-01-01 23:55'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.3 to 5.5 and 8 question 1 (owner: architecture owner with veto, tag arch-ok). Prior cards: TASK-75254 lanedec-freeze, TASK-75278 fabletrack. The enforcement (ownscheck keys) is in dtarchtags. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/architecture-owner.md: one named role, run singly, separate from the coordinator and both lane leads; veto through the card key arch-ok (set only by this role, required for a card that changes a decision-tagged file, like allow-adr); right to re-scope a fix card into a merge of two deciders; right to file deletion cards in any lane; queue duty (a card waiting on arch-ok is the role's queue; a stale queue is reported to the owner); limits (no feature code, no change to an owner-sourced contract line)
- [x] #2 docs/process/decision-files.md lists, per decision (survival, supply trip, merc, gear, what-to-do-next, character building, facts), the files that carry its tag and its one lane; card keys decision: <name> and arch-ok: true defined; the rules for a card in a decision file (one rule in the owner function or one deleted path; no new emit site, latch, cooldown, threshold site, mode switch or dark knob; a behaviour card names its metric and stays Proposed until a group is assigned)
- [x] #3 Falsifier 7 of the review recorded as the charter's own stop condition (cards waiting on arch-ok longer than on the merge queue)
- [x] #4 The role's name is left to the owner; docs only, no code
<!-- AC:END -->
