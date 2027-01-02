---
id: TASK-76360
title: 'dtdead-m4: delete dead stock of the mercenary (M4)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:52:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-76336
  - TASK-76335
  - TASK-76349
priority: medium
ordinal: 69587000
card: "dtdead-m4"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdead-m4
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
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
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M4: 9 groups, 11 of 32 merc.* knobs plus 5 adjacent have no effect on the shipped path (review 4.5): the paid-hire stack (7 paths, all inert, merc.hireGoldMult, freeRogueOnly, replaceAtAct2, rehireRatio, autoHire, bot.mercRetryMin, bot.mercHireMinGold, campaign.hireGoldAct2/3/5, aura tables that disagree for 3 of 7 classes; w.hirer is never assigned) until a window reader exists, merc.reviveReserveLow/High/Clvl, stopDeathsPerHour, stopGoldMult, reviveMaxPerHour, the pre-shop revive machinery with merc.reviveAfterKit, MercDied, MercAliveGate, Ctx.HaveTP, Knobs.Auto, mercWire.seen, the display-only survival.Ledger.Revive, the gold farm for a merc never owned. Related open cards: TASK-76279 mercbroke, TASK-76282 mercdowndrill (merc-down leave, keep). Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [ ] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [ ] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 17 lower (U); hire paths 7 to 0; merc.* knobs 32 to about 15 after dtmerc-owner
- [ ] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
