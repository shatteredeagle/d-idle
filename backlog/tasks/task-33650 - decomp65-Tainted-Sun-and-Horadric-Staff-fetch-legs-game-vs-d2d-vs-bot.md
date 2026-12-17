---
id: TASK-33650
title: 'decomp65: Tainted Sun and Horadric Staff fetch legs (Fangskin, Maggot Lair, chests and altar) game.exe against d2d and the bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 33650000
card: "decomp65"
branch: agent/decomp65
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d programs, no game run)"
result: "docs/research/decomp65-act2-staff-chain-2026-12-10.md: Fangskin's class has a fire El1 (no poison); Claw Viper fire and lightning side parts, Maggot Larva poison (5 percent, zero in Normal) and the Sand Maggot / Devourer spit (goospit1/3, level 1/4/8) all equal d2d from the real entry (20 of 20 V run); Fangskin and Coldworm class spawn stats 150 of 150 equal; chests and altar write no quest bit (upstream read), word 11 done only after a thanks line; egg hatch, SerpentCharge, Lightning Enchanted bolts and the Queen not run (U); no PR candidate; bot findings B1 to B5; offline, not verified live"
owns:
  - "docs/research/decomp65-act2-staff-chain-2026-12-10.md"
  - "tools/emu/d65_*"
  - "docs/research/data/decomp65-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 5285e5bbc (Merge agent/decomp65: Merge branch 'main' into decomp65); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after decomp60 and decomp64 the next Act 2 road legs for an earned Paladin and Sorceress are the Tainted Sun (Fangskin, altar) and the Horadric Staff fetches (Maggot Lair, Halls of the Dead chests). Done when: a trace doc carries V run comparisons of the monsters' melee side parts, spit and boss spawn stats against d2d, a read of the quest words, bot findings and a drill recipe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
