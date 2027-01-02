---
id: TASK-76359
title: 'dtdead-m3: delete dead stock of fight, flee, potion (M3)'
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
priority: medium
ordinal: 69586000
card: "dtdead-m3"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/deadm3
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/combat/"
  - "internal/resource/"
  - "data/"
  - "tools/ci/decision-budget.json"
  - "tools/ci/decisionbudget.py"
  - "docs/process/decision-files.md"
  - "docs/chickenpct.md"
exclusive: []
contracts: []
partial: true
partial_reason: "AC2 not proven: dtgolden unchanged, the commands-only pair and the effcfg census over stored runs are the lab's to run; only the offline tests, the drinksource/decide parity tests and effcfg --app --check (config 597b54dc936f, unchanged) ran here. Only the M1+M3 safety/drink/chicken items of the worklist were taken; the other M3 items (checkpoint, castGuardMode, leaveTime, REMOVE rows) are other cards."
result: "Deleted (merged, not verified live): Decide mana-drink branch and the 'mana-line' drinkRuleOf label with its fighter zeroing (M1-1, M3-6; rowmetrics_test.py only feeds a label string, unaffected; SafetyInput.ManaReady stays, read at fighter.go potion policy); bandhealth.go/.json + bandTune + budget entry (M1-3, M3-4); SafetyRule.Modes/SafetyModes/SafetyOverride/ForMode and Fighter.safetyRule hardcore branch (M1-4, M3-5; stagedTune reads f.hardcore only, SetHardcore stays). LIVE, kept: M3-10/M1-19 DrinkReads, read by internal/decide/thresholds (dtgolden) and ResolveDrink. Added one exported SafetyRule.Apply wrapper of apply. Counts: K 552 to 552, D 2233 to 2231, L 562 to 562; Go +10/-491 lines (all files +10/-510); config_hash unchanged 597b54dc936f. Per the coordinator (2027-01-04, not checked by me): the only consumer of the deleted SafetyModes/SafetyOverride/ForMode types was lab's dtgolden synthetic hardcore overlay test; lab adapts dtgolden to read the rule via the new SafetyRule.Apply wrapper, and this branch merges first. Lab neutral pair, coordinator-relayed, not run by me: dtdead-m3 bd012c06c9 vs its merge-base 3d5bebe1dd, commands-only, IDENTICAL on all lines (barbdual 44173 commands, det row 10324; same-new, same-base, cross x2). The golden part of AC2 (dtgolden unchanged, effcfg census) waits for dtgolden on main (coordinator: aa8875f643 adapted and ready in the free pool), so AC2 stays open."
evidence: "go vet + go test -p 1 -short of combat, decide, resource, loadout, scenario, watch, bot, cmd/d2bot; effcfg --app --check; decisionbudget.py --strict; contracts check; GOOS=windows vet didlebundle/didleupdate"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M3: 11 items (review 4.3), 8 of which overlap M1 (count each once): the checkpoint feature with its 9 knobs (dark ledger, owner pick: delete), castGuardMode 1 and 2 (owner pick: delete), combat.leaveTime waits for dtdark-rows (owner pick pending), the 14 REMOVE rows of the 2026-12-08 gate review still in code (14 of 14), the source-text-U Barbarian crowd rows that no arm exercises. Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [ ] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [ ] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 2 beyond M1 (U); REMOVE rows 14 to 0; checkpoint knobs 9 to 0
- [ ] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
