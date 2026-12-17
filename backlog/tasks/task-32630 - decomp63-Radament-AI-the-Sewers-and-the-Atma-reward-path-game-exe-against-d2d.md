---
id: TASK-32630
title: 'decomp63: Radament AI, the Sewers and the Atma reward path, game.exe against d2d and the bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 32630000
card: "decomp63"
branch: agent/decomp63
lane: next
verified: offline
controls: "free: docs and tools/emu only; emulator run of game.exe code, no game run"
result: "Radament run from game.exe's own code (V run): the Greater Mummy search (reach aip5 + 10, any undead, uniques excluded in Nightmare and Hell), the think-time quest hook FUN_00599420, the death hook and Atma's thanks (word 9 bits 1, 5, 13 at the kill, 0 and 13 at the thanks), the super unique spawn (level 19 / 52 / 86, random extra mods in Nightmare and Hell). d2d deviates in three search rules (D1, D2, D4) and lacks the think-time quest hook (D5); no PR candidate: no d2d-side harness exists for the search block. Bot findings: level floors below his spawn level, wrong comment. Offline, not verified live."
owns:
  - "docs/research/decomp63-radament-2026-12-10.md"
  - "docs/research/data/decomp63-search-run.txt"
  - "docs/research/data/decomp63-quest-hook-run.txt"
  - "docs/research/data/decomp63-death-run.txt"
  - "docs/research/data/decomp63-spawn-run.txt"
  - "tools/emu/d63_search.py"
  - "tools/emu/d63_quest_hook.py"
  - "tools/emu/d63_death.py"
  - "tools/emu/d63_spawn.py"
  - "tools/emu/d63_run.sh"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 39fd06351 (Merge agent/decomp63: Merge branch 'main' into decomp63); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned Paladin meets Radament next on the Act 2 road. Done when: his AI, the Sewers and the Atma reward path are traced from game.exe's own entries, compared with d2d and the bot, and the findings are in the repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Q1.. answered with addresses and tags, oracle started at the real entries
- [x] #2 deviations D1.. and bot findings B1.. listed, PR candidate verdict given
- [x] #3 drill recipe for the fork verbs and matrix cell updates written
<!-- AC:END -->
