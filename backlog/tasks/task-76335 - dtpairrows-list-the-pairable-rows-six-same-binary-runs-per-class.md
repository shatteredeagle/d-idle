---
id: TASK-76335
title: 'dtpairrows: list the pairable rows (six same-binary runs per class)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:35:00Z'
labels:
  - d2d
  - probe
  - lane-lab
dependencies:
  - TASK-76268
priority: high
ordinal: 69567000
card: "dtpairrows"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtpairrows
lane: now
verify_by:
  - "oracle:d2ddet-pair"
verified: U
partial: true
partial_reason: "AC1 asks six same-binary runs per class, the lab lane ran five per row (barbdual Barbarian 5/5, Sorceress det row 5/5 and 5/5 more); a sixth repeat (or the coordinator accepting five) closes it"
result: "merged, not verified live (docs). Barbarian barbdual row 5/5 identical, so the P-pair gate stays; 5 runs per row, not 6; merc row 4/5; board drill row non-pairable."
controls: "1 claim: a row is pairable after 5 identical same-binary runs (doc only, no gate claim). 2 event: a run with journal counts. 3 entry: per row in the doc (class, seed). 4 free: docs card. 5 seeds 11 and 23, 5 runs per row. 6 trees and tips named per row in the doc. 7 ticks or vmin per row, free where U. 8 judge: pair.sh --compare exit code. 9 free: not a must-fail card. 10 rule: 5 identical of 5, stop condition in section 4."
evidence: "run dirs exp-pgpair, exp-pgds, exp-pgdb, exp-pgdb2, exp-pgtrip, exp-pgtrip2, exp-pgtrip3 (2027-01-01), lab det dir pfx*, pft*, q3k*, q5k*, dsb3-*; see docs/probes/dt-pairable-rows.md"
owns:
  - "docs/probes/dt-pairable-rows.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-pair and section 7 Phase 0 step 1. Prior cards, do not duplicate: TASK-76268 pairrace (the pair.sh start-ordering bug, Proposed, this card depends on it and the coordinator should raise its priority), TASK-75251 detpair (commands-only compare, AC2 six identical runs still open), TASK-75114 d2ddetfloor. Today 2 of 3 stored same-config pairs are identical (V R2 5); on the tip two of two same-binary pairs diverge at command index 6. Done when the list exists and the counts are in the card result. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 After TASK-76268 (pairrace) is fixed: six same-binary runs on one combat-heavy row each for Barbarian and Sorceress; count of identical runs out of 6 recorded per row
- [x] #2 docs/probes/dt-pairable-rows.md lists every row as pairable (two same-binary runs identical) or non-pairable with the first diverging command index; only pairable rows may gate later cards
- [x] #3 Stop condition written in the file: if no combat-heavy row is pairable, P-pair is dropped as a gate and the chain-level merges (M6 level-slice tails, route choosers) move behind P-arms
<!-- AC:END -->
