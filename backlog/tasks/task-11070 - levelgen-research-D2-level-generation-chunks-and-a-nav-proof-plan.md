---
id: TASK-11070
title: 'levelgen: research D2 level generation chunks and a nav proof plan'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-07T20:20:00Z'
updated_date: '2026-12-07T20:20:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 734100
card: "levelgen"
no_milestone: "research for the nav corpus"
branch: agent/levelgen
verified: offline
owns:
  - "docs/research/d2-level-generation-chunks-2026-12-07.md"
evidence: "1.14d LvlPrest/LvlMaze/Levels counts from the local MPQ stack (scratch, not committed); d2d fork re/drlg.md (emulator-proven DRLG); fid-layout-act1 and gridwhole probes; recompilation prior art; d2mapapi | docs/research/d2-level-generation-chunks-2026-12-07.md."
result: "Hypothesis confirmed for maze and preset levels, partly for outdoor: levels are assembled from 1,091 LvlPrest defs (2,043 DS1), never mirrored; maze joins are by construction. Proof plan: per-template walks, per-tileset seam pairs, preset levels exhaustive, outdoor sampled by drlg-dump. Docs only, nothing verified live. | Cleanup 2026-12-20 (bclean-verify4): research doc; the claims are proven by the per-template nav proofs (TASK-11300, TASK-11742)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked whether levels are built from pre-made chunks so nav could be proven per chunk. Done when: a sourced doc answers per DRLG type and gives a revised nav proof plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/d2-level-generation-chunks-2026-12-07.md with a table per DRLG type, template counts and a verdict
- [x] #2 Revised nav corpus and proof plan with open points
<!-- AC:END -->
