---
id: TASK-1226
title: >-
  loadoutmodel: the didle.loadout/1 data model, validation, store and presets
  from today's profiles
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T10:10:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - T0
  - merged-not-verified
milestone: m-6
dependencies:
  - TASK-1187
priority: medium
ordinal: 578000
card: "loadoutmodel"
lane: next
ship: on
evidence: go test ./internal/combat -run TestPresetFromProfileEqualsRotation (every profile, levels 1 to 99, compiled example equals Profile.Rotation)
result: "Offline only, not verified live. internal/loadout: didle.loadout/1 (strict decode, names only, follow example, preset:<profile id>, auto or own slots), validation codes naming the class or skill, per-hero store loadout-<hero>.json with .bak and undo, Compile to delivery.Rotation. combat.Profile.Preset and ClassLibrary turn every profiles.json profile into a preset; TestPresetFromProfileEqualsRotation holds the compiled example equal to Profile.Rotation for every profile at levels 1 to 99. Auto wraps agency Plan.Rotation (Paladin and Sorceress test). Build-specific data: none in Go; classes, skills and delivery come from capabilities.json and profiles.json. Nothing reads a loadout yet: behaviour unchanged."
owns:
  - "internal/loadout/"
  - "internal/combat/preset.go"
  - "internal/combat/preset_test.go"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card L1 of docs/design/combat-loadout-2026-11-28.md (v1 = option A, Paladin demo first). Behaviour neutral: nothing reads a loadout in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Schema didle.loadout/1 with strict decode, names only, follow example/preset/auto/own, validation codes that name the class or skill (never a Sorceress fallback)
- [x] #2 Atomic per-hero store with .bak; a missing file means follow the example
- [x] #3 Preset from profile converter: compiled example equals Profile.Rotation for every shipped profile at every level (golden)
- [x] #4 Auto preset from the agency planner's Plan.Rotation
- [x] #5 Tests against Paladin and Sorceress plus one other class
<!-- AC:END -->
