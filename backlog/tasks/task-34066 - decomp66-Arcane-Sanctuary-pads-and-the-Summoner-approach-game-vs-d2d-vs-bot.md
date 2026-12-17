---
id: TASK-34066
title: 'decomp66: Arcane Sanctuary pads and the Summoner approach, game.exe against d2d against bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 34066000
card: "decomp66"
branch: agent/decomp66
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator, no game run)"
result: "docs/research/decomp66-arcane-summoner-2026-12-10.md: game.exe's own level 74 (40 seeds): pads are click-operated objects of four classes (192, 304, 305, 306, OperateFn 27), twin = same class in the same room (FUN_00581bf0 read, 800 of 800 groups exactly two); the bot hops class 192 only (16 of 40 pads unseen); Summoner reachable on foot from the portal in 35 of 40 seeds, not in 5, where 192-only pads reach him 0 of 5 and all classes 5 of 5; d2d level 74 layout, units, monsters, npcs, objgroups equal 24 of 24, collision 12 of 12; one small d2d deviation (pad landing cell, 110 of 400 differ by 1 to 2 subtiles, d2d side transcribed); no PR candidate; bot findings B1 to B6; offline, not verified live"
owns:
  - "docs/research/decomp66-arcane-summoner-2026-12-10.md"
  - "tools/emu/d66_*"
  - "docs/research/data/decomp66-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit a6c00bb00 (Merge agent/decomp66: Merge branch 'main' into decomp66); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Sorceress Teleport arrives at clvl 20 or 24, the Summoner approach is a known gap; the bot hops only one pad class and its Sanctuary assumptions were never compared with game.exe's own level. Done when: a trace doc decomposes the Sanctuary layout, the pads, the Summoner's room and journal from the real entries, with tags, bot findings and a drill recipe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
