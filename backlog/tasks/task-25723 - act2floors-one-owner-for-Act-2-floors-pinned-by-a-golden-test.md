---
id: TASK-25723
title: 'act2floors: one owner for Act 2 floors, pinned by a golden test'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T05:31:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 25611000
card: "act2floors"
no_milestone: "data hygiene follow-up of the act2offline probe"
branch: agent/act2floors
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/plandata"
result: "Not verified live (no gameplay change). Bot reads admission.json floors + levelplan-normal.json (Paladin slices); act2plan.json only reachcheck/sweep; questboard legacyFloor is display. Removed the unread act2plan duriel.minLevel/minMaxLife (the 150 vs 220 copy; enforced 220 stays in admission road act2_duriel_lair). Golden tests in internal/plandata/act2floors_test.go pin resolved floors per archetype, act2plan slices, Paladin levelplan Act 2 slices, quest legacyFloor. OPEN, both read in different paths, today kept: (1) act2plan entries Claw Viper 21/23, Tunnels 22/24, Arcane 24/26 are plan chooser entries above the admission floors 18/20, 19/21, 20/22 (different concept; prior art SoloLeveling gates by clvl/area, keep floors low); suggested arm: admission floors raised to the plan entries as paired row -floor. (2) Druid act2plan life 190-230 vs admission caster 90-150 (reach only): arm: reach druid rows derived from admission. (3) Paladin levelplan exits 25/26/27/28 vs act2plan 21/23/25/27 (bot vs reach): arm: Paladin levelplan exits at act2plan values. (4) Summoner quest legacyFloor 28 display vs Arcane road floor 20/22 (board words only): arm: legacyFloor 24/26 like tombs."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Act 2 floors live in three homes with seven conflicts (docs/probes/act2-offline-2026-12-09.md O6). Done when: each conflict has one owner or is pinned and listed; no gameplay change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Act 2 floors resolved per class pinned by a golden test; unread Duriel floors removed
- [x] #2 Remaining conflicts listed in the card result with prior-art value and suggested arm
<!-- AC:END -->
