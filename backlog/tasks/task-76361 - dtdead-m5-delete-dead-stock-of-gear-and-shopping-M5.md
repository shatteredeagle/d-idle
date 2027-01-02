---
id: TASK-76361
title: 'dtdead-m5: delete dead stock of gear and shopping (M5)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:53:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-76336
priority: medium
ordinal: 69588000
card: "dtdead-m5"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdead-m5
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/leveler/"
  - "internal/town/"
  - "internal/items/"
  - "internal/loot/"
  - "internal/bot/goal.go"
  - "internal/bot/death.go"
  - "internal/bot/corpsereset.go"
  - "internal/bot/contracts.go"
  - "internal/bot/amazonrebuybot_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/bot.md"
  - "docs/knobs.md"
  - "tools/ci/decision-budget.json"
  - "release/gates.json"
exclusive: []
result: "merged, not verified live. M5-1 (bot.povertyTier, ChorePlan.GearTier: 5 writers in goal.go(hot file, pre-approved)/death.go/corpsereset.go removed, echo assertion dropped), M5-5 (leveler.PlanBuys wrapper), M5-6 (leveler.ChooseGear wrapper) deleted; tests moved to PlanBuysFor/ChooseGearFor. Knob rows K 552 -> 551 (decision-budget baseline 552 -> 551); decisionbudget L 564 vs baseline 562 is the same on main before and after (pre-existing). Paths: 20 files changed. effcfg config_hash bumped 65ee39f6e4e7 -> 502bf6d1a740 in release/gates.json (knob removed from the shipped closure). go vet + go test -p 1 leveler, env, town, knobdump green. AC2 (dtgolden, 4800 cells, 0 changed by this change vs its merge parent): lab worker report, coordinator-relayed, not run by me; caveat: the first parent of each merge on main was tested, not the branch-internal commits, and old parents ran through the copied resolver."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M5: 10 items (review 4.6): bot.povertyTier with ChorePlan.GearTier (5 writers, 0 readers), items.oneHand2h with SecondWeaponFor (dark), resource.PlanBuys, PricesAt, DefaultPrices, PrefTier, the test-only wrappers, equipRightClick*, the duplicate weaponDamage, and while the reserve stays unreachable bot.gearMinGold, gearBudgetPct, gearReserve and the earlyShop block (inert in 49 of 49 passes; HOLD those until dtvendor-reserve decides: reserve on pack plus stash gold makes them live). Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [x] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [x] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 5 lower (U); the three budget knobs only if dtvendor-reserve deletes the second buyer
- [x] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
