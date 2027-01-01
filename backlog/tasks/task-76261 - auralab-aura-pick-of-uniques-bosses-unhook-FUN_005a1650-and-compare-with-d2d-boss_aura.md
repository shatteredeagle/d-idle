---
id: TASK-76261
title: 'auralab: aura pick of uniques/bosses, unhook FUN_005a1650 and compare with d2d boss_aura'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T23:29:00Z'
labels:
  - d2d
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69554000
card: "auralab"
serves: "upstream"
no_milestone: "decomp bossaura TASK-76253 open U (aura pick); below umblastlab critd1lab strafeammolab"
branch: agent/coord-1231c
lane: later
verified: U
result: "card only: not started; not verified live"
partial: true
partial_reason: "card filed from decomp bossaura; work not started"
owns:
  - "backlog/tasks/"
  - "tools/emu/umod_aura_pick.py"
  - "docs/research/aura-pick-result.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp bossaura (docs/research/boss-aura-mods-trace.md, agent/bossaura 8d2052995a) left the aura pick U: the earlier oracle hooked FUN_005a1650 out (tools/emu/umod_stats.py:73). Compare the picked row and level with d2d boss_aura (components/rules/monsters/uniques.hpp:277-286, uniques.cpp:365-373, ai.cpp ~4188 on upstream main). Emulator only, nice 19, any hour; no game. Done when: result doc written with V-run numbers; nothing posted upstream without the owner's go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 unhooked FUN_005a1650 oracle swept over >=100,000 name seeds (incl. 666 high word) x monster levels 1..110 x superunique ids (37 takes Fanaticism); d2d boss_aura run as d2d code; 0 differ, or first mismatches listed in docs/research/aura-pick-result.md with tags
<!-- AC:END -->
