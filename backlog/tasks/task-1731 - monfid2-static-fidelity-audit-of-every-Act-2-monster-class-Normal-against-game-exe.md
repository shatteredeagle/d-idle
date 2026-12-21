---
id: TASK-1731
title: >-
  monfid2: static fidelity audit of every Act 2 monster class (Normal) against
  game.exe
status: Done
assignee:
  - pro-runner
created_date: '2026-12-04T19:30:00Z'
updated_date: '2026-12-15T21:18:00Z'
labels:
  - d2d
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 737000
card: "monfid2"
no_milestone: "follows the fidelity line (bossfidelity, fidstatic, fiddyn)"
controls: "static audit only: no emulator job, no game, V run counts are those of the cited earlier traces"
owns:
  - "docs/research/act2-monster-fidelity-2026-12-04.md"
exclusive: []
branch: agent/monfid2
contracts: []
result: "Consolidated Act 2 page act2-monster-fidelity-2026-12-04.md: 57 Normal ids in 23 AI families derived from Levels/MonStats (D), 24 verdict rows (9 MATCH, 9 PARTIAL, 6 UNTESTED) merging parts A-D with decomp54/56/59/60/61/66, layer table L1-L15, top 10 with closing steps. Static: nothing re-run, not verified live. [bclean-verify2 2026-12-20] Closed offline: static audit of the Act 2 monsters (57 ids, 24 verdict rows); read-only research, no live check applies. Independent d2-reviewer read not run (U)."
evidence: "docs/research/act2-monster-fidelity-2026-12-04.md"
verified: "offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: second pass of monfid1 for Act 2 (Rocky Waste to Arcane Sanctuary, Radament, Summoner, Duriel area). Done when: class list from data, one verdict row per family, ranked top 10, reuse the layer table of act1-monster-fidelity-2026-12-04.md section 5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Class list of every Act 2 monster id derived from levels.txt and monstats
- [x] #2 One verdict row per class family with tags and the layer status against the fork head
- [x] #3 Top 10 ranked open items with closing steps
<!-- AC:END -->
