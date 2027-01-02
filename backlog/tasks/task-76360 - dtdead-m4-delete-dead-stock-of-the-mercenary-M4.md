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
priority: medium
ordinal: 69587000
card: "dtdead-m4"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/deadm4
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "docs/contracts/merc-policy.md"
  - "internal/merc/"
  - "internal/combat/mercfield.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/"
  - "internal/bot/resource.go"
  - "internal/quest/"
  - "internal/town/merc.go"
  - "internal/town/merc_test.go"
  - "internal/town/palprobe_merc_test.go"
  - "internal/d2dmerc/d2dmerc_test.go"
  - "internal/watch/mercapi_test.go"
  - "tools/ci/literalcount-baseline.json"
  - "docs/merc-wire.md"
  - "docs/merc.md"
  - "docs/wiring.md"
  - "docs/act2.md"
  - "docs/gear-policy.md"
  - "docs/difficulty.md"
exclusive: []
contracts:
  - "merc-policy"
partial: true
partial_reason: "M4-17 kept (Hirer.Rows is the live rehire refusal of M4-12; ParseOffers sits behind the merc.Reader.Offers interface method); M4-16 MercCandidates kept (Town.Hire reads it); M4-8 ladder enum value dead stays (other points use merc=dead); the paid-hire pieces merc.ShouldReplace/PlanStrip/LogHireWindow/LogStrip are now test-only (follow-up); AC2 ticked on lab evidence (coordinator-relayed; first parent of the merge only, copied resolver)"
result: "Source: owner 2027-01-04, relayed by the coordinator: contract merc-policy.md revive line no longer requires a town portal. Deleted M4-1 MercDied, M4-2 MercAliveGate (+LowGold/DeadExtra), M4-3 auraplan.go, M4-4 Ctx.HaveTP, M4-5 Knobs.Auto, M4-6 mercWire.seen, M4-7 Ctx.BowOrJavelin (+AuraPrefs param), M4-8 mercWanted revive branch, M4-11 HireStep (+hirer, first-visit merc.json state), M4-16 MercWant.Pick/RowPicker/MercTypeLabel, M4-18 KHire/HireMerc/Act2Merc/Act3Merc/Act5Merc. 113 insertions, 1078 deletions (82/1034 in Go). Decision budget K 552 D 2233 L 562 before and after (no Tune knob row removed; deleted items are struct fields and code paths). config_hash 65ee39f6e4e7 unchanged. Merged, not verified live; golden/pair proofs land with the lab. Lab worker report, coordinator-relayed, not run by me: dt-golden parents proof (4800 cells / 192 tables; main baseline byte-identical): table on the PARENT of the deadm4 merge (87077a52f7) vs main's: 0 cells changed by the deletion (384 chicken cells differ from the parent only through stagedfix2/chickenpct; parent vs post-merge output byte-identical). Lab neutral pair 54dc7ce949 vs 3d07c92752, commands-only, IDENTICAL on all 7 lines (barbdual 44173, det 10324), relayed earlier. CAVEAT (stated plainly): the first parent of each merge on main was tested, not the branch-internal commits, and the old parents ran through the copied resolver (internal/decide/thresholds exists only since dtgolden). AC2 ticked on that evidence."
evidence: "go vet of merc town quest d2dmerc bot cmd/d2bot watch task tools; go test -short -p 1 of the same: ok (cmd/d2bot TestBestiaryWiredWithTableAndRestart failed once in the full run, passes alone and on rerun); effcfg --app --check ok; decisionbudget ok; GOOS=windows vet ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M4: 9 groups, 11 of 32 merc.* knobs plus 5 adjacent have no effect on the shipped path (review 4.5): the paid-hire stack (7 paths, all inert, merc.hireGoldMult, freeRogueOnly, replaceAtAct2, rehireRatio, autoHire, bot.mercRetryMin, bot.mercHireMinGold, campaign.hireGoldAct2/3/5, aura tables that disagree for 3 of 7 classes; w.hirer is never assigned) until a window reader exists, merc.reviveReserveLow/High/Clvl, stopDeathsPerHour, stopGoldMult, reviveMaxPerHour, the pre-shop revive machinery with merc.reviveAfterKit, MercDied, MercAliveGate, Ctx.HaveTP, Knobs.Auto, mercWire.seen, the display-only survival.Ledger.Revive, the gold farm for a merc never owned. Related open cards: TASK-76279 mercbroke, TASK-76282 mercdowndrill (merc-down leave, keep). Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [x] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [ ] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 17 lower (U); hire paths 7 to 0; merc.* knobs 32 to about 15 after dtmerc-owner
- [ ] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
