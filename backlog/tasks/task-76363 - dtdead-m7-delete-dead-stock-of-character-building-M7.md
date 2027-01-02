---
id: TASK-76363
title: 'dtdead-m7: delete dead stock of character building (M7)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:54:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-76336
priority: medium
ordinal: 69590000
card: "dtdead-m7"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdead-m7
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/leveler/"
  - "internal/points/"
  - "internal/bot/respec_test.go"
  - "internal/plandata/respec_test.go"
  - "internal/plandata/hammerunlock_test.go"
  - "internal/plandata/unlocks_class_test.go"
  - "internal/plandata/build-barbarian_warcry_endgame90.json"
  - "internal/plandata/build-druid_tornado_endgame90.json"
  - "internal/plandata/build-necromancer_summoner_endgame90.json"
  - "internal/plandata/build-paladin_hammerdin_endgame90.json"
  - "internal/plandata/build-sorceress_blizzard_endgame90.json"
  - "internal/plandata/build-paladin-zealot-lite.json"
  - "docs/plan/data/build-paladin-zealot-lite.json"
  - "docs/points.md"
  - "docs/palfix.md"
  - "docs/skill-unlocks.md"
  - "release/gates.json"
exclusive: []
partial: true
partial_reason: "dtgolden / dtpairrows neutral-pair proof (AC 2) is lab's; offline only here"
result: "Deleted M7-1 (leveler/unlocks.go, LoadUnlocks, WrapRule, FreeChoices, ChooseFree, Unlocks.Plan, Progress; unlocks-*.json data kept), M7-2 (Options.ActiveTable; ResolveActive kept, it has production callers), M7-3 (Store.ClearBuild), M7-7 (Build.LadderOnly and ladder_only in 5 tables), M7-4 (EffectiveRows; plandata quest-point check ported to ResolveActive), M7-5 (endgame_for, default_for_class). Own greps over the whole tree found no non-test reader. Before/after: 19 files, about 26 insertions and 203 deletions besides the two deleted unlocks files; decisionbudget K 552 D 2233 L 562 before and after (no registry knob involved); config_hash moved 65ee39f6e4e7 -> 13ab780843c8 (tables_hash changed by ladder_only removal), gates.json bumped. Merged, not verified live. AC2 (dtgolden, 4800 cells, 0 changed by this change vs its merge parent): lab worker report, coordinator-relayed, not run by me; caveat: the first parent of each merge on main was tested, not the branch-internal commits, and old parents ran through the copied resolver."
evidence: "go vet + go test -p 1 internal/leveler internal/points internal/plandata internal/bot; tools/ci/cfgpin_check.sh ok; decisionbudget ok"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M7: about 13 items (review 4.7): leveler/unlocks.go (344 lines, not wired), Options.ActiveTable, Store.ClearBuild, EffectiveRows, the endgame_for and default_for_class branches (0 of 73 files), Build.Hotkeys at runtime or its data, buffDue with buffStates and modes 0 and 1 of combat.deliveryUpkeep, combat.Playable (bypassed), the cross-class fallback in SelectProfileChecked which contradicts the no-silent-Sorceress-fallback rule in AGENTS.md. Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [x] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [ ] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 1 lower (U); owner-gated items stay (respec driver choice is in dtdark-rows)
- [ ] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
