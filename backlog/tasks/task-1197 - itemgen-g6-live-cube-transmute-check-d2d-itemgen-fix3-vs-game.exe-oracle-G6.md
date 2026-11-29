---
id: TASK-1197
title: >-
  itemgen-g6: live cube transmute check, d2d itemgen-fix3 vs game.exe oracle
  (G6)
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T03:03:00Z'
updated_date: '2026-11-29T03:35:00Z'
labels:
  - d2d
  - probe
milestone: m-7
dependencies: []
priority: medium
ordinal: 566000
card: "itemgen-g6"
lane: next
ship: on
evidence: "docs/probes/itemgen-live-check-2026-11-28.md: about 150 real transmutes in a headless d2d of itemgen-fix3 compared with drops.py cube"
owns:
  - "docs/probes/itemgen-live-check-2026-11-28.md"
  - "docs/probes/test-characters.md"
exclusive:
  - "d2d-control-socket"
  - "d2d-lab-binary"
contracts: []
result: "VERIFIED LIVE (headless d2d of fork itemgen-fix3 3f26aaede on the worker host): 219 real cube transmutes (8 forced recipes, socket rows 123-126, caster crafted 88/89, rare reroll 61, magic reroll 60) match game.exe's cube (FUN_00565ab0 in the emulator, 2000 seeds per cell): 0 recipe misses, 0 categories outside the oracle, forced rows 58/58, no test rejected after Holm (alpha 0.01; a close magic-reroll affix p was not confirmed by a 72-item follow-up). Inputs seeded (SETUP, ledgered), writes after start 0. No fork change. Build-specific: none (generator data only). docs/probes/itemgen-live-check-2026-11-28.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

G6 of docs/research/d2d-item-generator-gaps-2026-11-28.md section 3.2: lab-level confirmation that a real d2d process from itemgen-fix3 makes the same cube output distributions as game.exe. Done when the probe doc carries the verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2d app built from fork itemgen-fix3 3f26aaede (new bin name, provenance file)
- [x] #2 about 150 transmutes: 8 forced recipes, socket rows 123-126, a crafted class, rare and magic reroll; inputs seeded (SETUP), writes after start 0
- [x] #3 oracle cells (drops.py cube, same row, clvl, base, ilvl) and per-family statistics with Holm correction
- [x] #4 probe doc with verdict; test character recorded
<!-- AC:END -->
