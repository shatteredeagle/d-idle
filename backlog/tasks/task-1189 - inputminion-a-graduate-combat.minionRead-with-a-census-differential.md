---
id: TASK-1189
title: 'inputminion-a: graduate combat.minionRead with a census differential'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:24:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 564000
card: "inputminion-a"
lane: next
ship: on
evidence: "TestCensusDiffNecromancer and TestCensusDiffAssassinGroups: read vs snapshot census agree silently, differ with one log line; failed read falls back (synthetic, no live run)"
owns:
  - "internal/combat/minionread.go"
  - "internal/combat/minions.go"
  - "internal/combat/fighter.go"
  - "internal/combat/minions_test.go"
  - "internal/combat/necro_data_test.go"
  - "internal/combat/censusdiff_test.go"
  - "internal/env/tuning.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "data/darklaunch/combat.minionRead.json"
exclusive: []
contracts: []
result: "combat.minionRead graduated (default on, knob retired): the fork read is used whenever a reader is wired, a failed read falls back to the snapshot census, a disagreement logs one `combat minion census differs` line. Synthetic proof only (offline tests, Necromancer and Assassin), not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Census differential logs once per distinct read-vs-snapshot pair, tested on Necromancer and Assassin
- [x] #2 Knob removed, RetiredKnobs entry, ledger status default-on, docs/knobs.md regenerated
<!-- AC:END -->
