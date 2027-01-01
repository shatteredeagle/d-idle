---
id: TASK-76362
title: 'dtdead-m6: delete dead stock of what-to-do-next (M6)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:53:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-76336
  - TASK-76335
  - TASK-76349
priority: medium
ordinal: 69589000
card: "dtdead-m6"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdead-m6
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/bot/questboard.go"
  - "internal/plandata/actgates.json"
  - "internal/readiness/"
  - "data/questboard/"
  - "data/darklaunch/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M6: 8 groups (review 4.2): the boardLegacy() arm with its 20 branches, repairLocked and the !Options.SM constructors (SM is forced true at bot/questboard.go:105), Plan.DifficultyFor, task.ReadyForNext, the display-only internal/readiness evaluator, unreachable archetype rows in actgates.json, boss.andarielHold (inert with the board on), the 25 dark-ledger rows of retired knobs, stale notes in refusal.json and resume.json, the NextTarget training label that nothing reads. The second quest driver (quests.board 0, taskStep) waits for a census of which gates still set 0. Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [ ] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [ ] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 1 lower (U); boardLegacy() sites 20 to 0; stale ledger rows 25 to 0; arm overrides equal to default 522 to 0 (with dtdark-rows)
- [ ] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
