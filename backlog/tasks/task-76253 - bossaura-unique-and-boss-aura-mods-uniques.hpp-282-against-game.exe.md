---
id: TASK-76253
title: 'bossaura: unique and boss aura mods (uniques.hpp:282) against game.exe'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T21:26:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69551000
card: "bossaura"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/bossaura
lane: next
verified: U
result: "trace written; table V run (earlier), d2d rows match; pick RNG and minion skip still U; no PR candidate; not verified live"
evidence: "docs/research/boss-aura-mods-trace.md; upstream read only; tools/preflight-local.sh"
owns:
  - "docs/research/boss-aura-mods-trace.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 00:42'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Open U from umoddeath trace: uniques.hpp:282 boss auras not re-read. Base: docs/research/unique-immunity-cap-trace.md (immcap, sibling), monster-mods-trace.md. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe aura mod setup for uniques/bosses (MonUMod aura ids, skill level, which monsters) named with addresses; d2d uniques.hpp:282 side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, bot effect (aura damage/resist on Act 1 bosses), oracle plan if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
