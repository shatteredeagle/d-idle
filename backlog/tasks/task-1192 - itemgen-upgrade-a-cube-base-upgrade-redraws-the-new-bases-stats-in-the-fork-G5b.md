---
id: TASK-1192
title: >-
  itemgen-upgrade: a cube base upgrade redraws the new base's stats in the fork
  (G5b)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:27:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - d2d
  - feature
  - d2d-items
  - fidelity
milestone: m-7
dependencies:
  - TASK-1183
  - TASK-1184
priority: high
ordinal: 565000
card: "itemgen-upgrade"
lane: next
evidence: "game.exe's FUN_00557ab0 (quality step off) in the emulator vs the fork's cube_make on 7 exceptional / elite bases, 200 fingerprints each: defence and durability equal"
owns:
  - "docs/research/itemgen-oracle.md"
exclusive:
  - "fork-branch:itemgen-upgrade"
contracts: []
result: "fork branch itemgen-upgrade 66e35dbea, 583ce9909 (pushed): base upgrade redraws defence and durability from the new base; equal to the emulator 1400/1400; test_cube passes. Not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Gap doc 2.3 U1 / U3 with G5's trace (TASK-1183): an upgraded item kept its old defence and durability. Done when: the fork redraws them as game.exe does, proved against the emulator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 useitem,mod,exc / eli changes the code to the tier's base; a copied input takes two game-seed draws per unit and its unit seed restarts from the fingerprint
- [x] #2 armor durability then defence (weapons: stack, durability) redrawn from the new base; the ethereal flag kept without its bonus; mod chances on the unit seed, values on the own seed
- [x] #3 defence and durability equal to the emulator on 7 bases x 200 fingerprints; test_cube passes
- [x] #4 committed and pushed on the fork's private remote the same day (fork branch itemgen-upgrade, commits 66e35dbea, 583ce9909)
<!-- AC:END -->
