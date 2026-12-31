---
id: TASK-76248
title: 'tppos: where the Town Portal opens relative to the caster (risk map: 0.6 cells south in d2d)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T20:20:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69551000
card: "tppos"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/tppos
lane: next
verified: U
result: "Finding, no PR candidate: caster-side portal uses game.exe arguments (V read), no constant offset; 0.6 cells unexplained (U); town twin nearest_free vs twin_spot is D1 (I). Docs only, not verified live."
evidence: "read of upstream travel.cpp, level.hpp, gamedata.hpp; docs/research/town-portal-position-trace.md"
owns:
  - "docs/research/town-portal-position-trace.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 22:26'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/research/d2d-fidelity-riskmap.md todo 'town portal opens 0.6 cells south of the caster'. Base: docs/research/town-portal-trace.md and decomp-row25-trace.md. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe portal placement rule named with addresses; d2d side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, bot effect, oracle plan if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
