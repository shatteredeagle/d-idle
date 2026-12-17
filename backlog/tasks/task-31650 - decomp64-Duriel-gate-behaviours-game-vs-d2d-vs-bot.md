---
id: TASK-31650
title: 'decomp64: Duriel gate behaviours (attack choice, lair entry, spawn stats, hand-in) game.exe against d2d and the bot'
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
ordinal: 31650000
card: "decomp64"
branch: agent/decomp64
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d program, no game run)"
result: "docs/research/decomp64-duriel-gate-2026-12-10.md: Duriel made by game.exe's real room population (level 73) in a LoD game: life 3,995 / 55,799 / 84,524, defence 112 / 907 / 2,044, cold resist 50 / 75 / 95; spawn and swing stats equal d2d in 66 of 66 fields (V run); his think (Smite, Jab, A1 a third each in melee, never A2 or Charge) V run, d2d rule read equal; kill and Tyrael hand-in V read both sides (quest handlers not run); latent classic-column difference only; no PR candidate; bot findings B1 to B6 (act2.go life comment, no resists, ColdAura radius, Tyrael is in the lair); offline, not verified live"
owns:
  - "docs/research/decomp64-duriel-gate-2026-12-10.md"
  - "tools/emu/d64_*"
  - "docs/research/data/decomp64-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 6cb592f69 (Merge agent/decomp64: Merge branch 'main' into decomp64); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Duriel is the Act 2 gate boss for the Sorceress and the Paladin; after decomp58c and decomp59 his attack choice, lair entry, spawn stats and the hand-in were still unverified. Done when: the trace doc carries a V run of the real spawn path and of the think against d2d, and a read of the quest hand-in, with bot findings and a drill recipe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
