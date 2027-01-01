---
id: TASK-76251
title: 'immcap: unique and champion immunity pick, the cap at FUN_005a1370 (uniques.hpp:238) against d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T21:12:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69551000
card: "immcap"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/immcap
lane: next
verified: U
result: "Verdict clean: FUN_005a1370 (stop all adds at 2 of 6 resists >= 100) matches d2d boss_stats (V run 100k earlier cards); bot finding B1 (affix.go fallback), no PR candidate. Docs only, not verified live."
evidence: "docs/research/unique-immunity-cap-trace.md; cited runs verifyresistq.md, pr-mods-proof.md"
owns:
  - "docs/research/unique-immunity-cap-trace.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 00:26'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Open U from umoddeath trace (docs/research/unique-mods-thief-bossdeath-trace.md): uniques.hpp:238 'at most two immunities skipped, 005a1370'. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe immunity pick and the cap (FUN_005a1370 and callers) named with addresses; d2d uniques.hpp:238 side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, bot effect (Act 1 uniques, immune casts), oracle plan if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
