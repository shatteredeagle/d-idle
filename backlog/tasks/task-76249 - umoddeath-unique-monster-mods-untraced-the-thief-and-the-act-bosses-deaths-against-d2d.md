---
id: TASK-76249
title: 'umoddeath: unique monster mods untraced, the thief and the act bosses'' deaths, against d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T20:46:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69551000
card: "umoddeath"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/umoddeath
lane: next
verified: U
result: "trace written docs/research/unique-mods-thief-bossdeath-trace.md: thief clean (mod 24 disabled, upstream PR 370 merged), act boss deaths covered by merged upstream PRs, no PR candidate; S and V read only, not verified live, no emulator run"
evidence: "gh pr view 370 258 1236 1330 1343 1434 (read), upstream uniques.hpp read, docs/research read; tools/preflight-local.sh"
owns:
  - "docs/research/unique-mods-thief-bossdeath-trace.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 23:05'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/research/d2d-fidelity-riskmap.md todo 'unique monster mods untraced: the thief, the act bosses deaths'; rules/uniques.hpp lists untraced picks. Base: docs/research/monster-mods-trace.md, decomp-row27/ other mod traces. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe behaviour for the thief unique and the act bosses' death hooks named with addresses; d2d side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean per item, bot effect, oracle plan if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
