---
id: TASK-1226
title: 'loadoutmodel: the didle.loadout/1 data model, validation, store and presets from today''s profiles'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T10:10:00Z'
labels:
  - bot
  - feature
  - T0
dependencies: []
priority: medium
ordinal: 578000
card: "loadoutmodel"
lane: next
ship: on
evidence: go test ./internal/combat -run TestPresetFromProfileEqualsRotation (every profile, levels 1 to 99, compiled example equals Profile.Rotation)
owns:
  - "internal/loadout/"
  - "internal/combat/preset.go"
  - "internal/combat/preset_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card L1 of docs/design/combat-loadout-2026-11-28.md (v1 = option A, Paladin demo first). Behaviour neutral: nothing reads a loadout in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Schema didle.loadout/1 with strict decode, names only, follow example/preset/auto/own, validation codes that name the class or skill (never a Sorceress fallback)
- [ ] #2 Atomic per-hero store with .bak; a missing file means follow the example
- [ ] #3 Preset from profile converter: compiled example equals Profile.Rotation for every shipped profile at every level (golden)
- [ ] #4 Auto preset from the agency planner's Plan.Rotation
- [ ] #5 Tests against Paladin and Sorceress plus one other class
<!-- AC:END -->
