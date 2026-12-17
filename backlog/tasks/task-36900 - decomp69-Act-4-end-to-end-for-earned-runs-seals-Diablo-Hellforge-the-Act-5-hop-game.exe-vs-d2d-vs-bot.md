---
id: TASK-36900
title: 'decomp69: Act 4 end to end for earned runs (arrival, Izual, Hellforge, the five seals, Diablo, the Act 5 hop) game.exe vs d2d vs bot'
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
ordinal: 36900000
card: "decomp69"
branch: agent/decomp69
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator, no game run)"
result: "docs/research/decomp69-act4-2026-12-10.md: Act 4 on game.exe (V run + V read): all of 103 to 108 reachable on foot in 24 of 24 seeds (Izual, River of Flame waypoint, Hellforge, star, all 5 seals); seal variants per arm measured over 40 seeds, the bot's Kolbot probes and node paths fit exactly; seal rule (boss from seals 392/394/396 only, Diablo needs 5 seals plus 3 kills), Tyrael portal and Hellforge (Soulstone, 3 blows, Cain) read in game.exe and equal d2d; level data 103-108 equal d2d (one kind per process); no PR candidate; bot findings B1 (no click on portal 566 after Tyrael), B2 (quest words 26/27 swapped), B3 (seal boss alive means no Diablo), B4 (Hellforge without Cain), B5-B11; offline, not verified live"
owns:
  - "docs/research/decomp69-act4-2026-12-10.md"
  - "tools/emu/d69_*"
  - "docs/research/data/decomp69-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 73f1585c4 (Merge agent/decomp69: Merge branch 'main' into decomp69); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Act 4 was never run by the bot and its seal layouts, Diablo trigger and Hellforge procedure are Kolbot lore (U). Done when: the trace doc answers the Act 4 questions with V run (game.exe's own generator) and V read tags, lists d2d deviations and ranked bot risks, and carries a lab drill recipe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
