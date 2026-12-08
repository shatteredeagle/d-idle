---
id: TASK-19701
title: 'sorcgear: Sorceress earned row sorc-b sets leveler.gearScore so a clean run reads Earned'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T13:29:00Z'
labels:
  - bot
  - bug
milestone: m-14
dependencies: []
priority: medium
ordinal: 18201000
card: "sorcgear"
branch: agent/sorcgear
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "cmd/d2scenario/earnedrows_test.go"
result: "level.fresh-andariel-sorc-b now sets leveler.gearScore 1 (Paladin arm B way: a row knob that runBasis reads into label_basis.gear_score), so a clean Sorceress run reads Earned; sorc-a stays the default-equip control (Unverified, like Paladin a). Golden regenerated, test TestEarnedAndarielRowsLabel. Offline only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 level.fresh-andariel-sorc-b sets leveler.gearScore 1 like Paladin arm B; golden regenerated
- [x] #2 offline test: sorc-b and Paladin b read Earned, sorc-a and Paladin a (controls) Unverified
<!-- AC:END -->
