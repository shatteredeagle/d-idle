---
id: TASK-1711
title: 'necroboss: Necromancer boss rows as data (Iron Maiden when, keys, table point)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
updated_date: '2026-12-05T15:41:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: high
ordinal: 747000
card: "necroboss"
branch: agent/necroready2
lane: later
verified: U
owns:
  - "tools/provingground/golden/setup-played.tsv"
  - "internal/leveler/necroapply_test.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/build-necromancer_leveling_normal30.json"
  - "internal/combat/necro_data_test.go"
evidence: docs/research/necromancer-readiness-2026-12.md
result: "Offline, verified by unit test only (not live). Iron Maiden row: when eliteOrBoss, FIRST curse row (outranks Amplify Damage on a boss: one curse group per target), keys f7 (bonespear, table hotkey F7 from clvl 12) and f9 (summoner, inert: the summoner table buys no point). Table necromancer_leveling_normal30 row 12 is Iron Maiden (Teeth ends at 13), leveler dead-point test updated. Golem recast beside the boss is the existing golem-first rule (planSummon, profile golems): no new row needed. Build-specific: both rows are in the two profiles and the one table. Whether keyless casting works on d2d is still U (arena)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Normal act-boss answer of every guide is Iron Maiden plus a Clay Golem recast beside the boss (Maxroll, V), but the Necromancer profiles carry Iron Maiden with no `when` (markChoose skips such a row, internal/combat/mark.go), no F key, and the leveling table buys no Iron Maiden point; Decrepify and Weaken have no key either. Done when: the rows are data. Runs after slotwhen (same profiles.json, one owner per wave). Source: docs/research/necromancer-readiness-2026-12.md section 4, card 2. Build-flexibility: rows live in the profile and table; two-build test (Necromancer bonespear and summoner).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 profiles bonespear (and summoner) carry Iron Maiden with when eliteOrBoss and a key (or the d2d by-id path is shown to need none), the table buys one Iron Maiden point at the guide level, and the golem recast beside a boss is a profile row, not Go
- [x] #2 a unit test on two builds (bonespear and summoner) proves Iron Maiden is chosen for a boss target and skipped for trash; nothing casts at the hero own feet
- [x] #3 no Go skill-name or class literal added; says in the result which rows are build-specific
<!-- AC:END -->
