---
id: TASK-25740
title: >-
  decomp53: L9 monster path and crowd at doors and corners vs game.exe, Blood
  Moor and Cave 1
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T16:50:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - oracle
milestone: m-18
dependencies: []
priority: medium
ordinal: 25618000
card: "decomp53"
branch: agent/decomp53
lane: next
verified: U
result: "docs/research/decomp53-path-crowd-2026-12-09.md: L9 path and crowd V run on both sides (game.exe emulator vs d2d in a scratch upstream main 0142971cb build): 28,800 real Blood Moor and Cave 1 pairs, 16 differ before, 0 after (D1: a spot walk uses toward near 1 in game.exe, 0 in d2d); crowd 58,730 probes, 61 differ, one cause (a mover lift clears a neighbour footprint, D2; control 0 of 39,146); no path or crowd commit upstream since the lab pin; no PR candidate; bot findings B1-B3 described; offline, not verified live"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp53-path-crowd-2026-12-09.md"
  - "tools/emu/dp53_path_oracle.py"
  - "tools/emu/dp53_crowd_oracle.py"
  - "tools/emu/dp53_cmp.py"
  - "tools/emu/dp53_crowd_repro.py"
  - "tools/emu/dp53_harness"
  - "docs/research/data/decomp53-path.txt"
  - "docs/research/data/decomp53-crowd.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with method, V-run path and crowd numbers, deviations, bot findings
<!-- AC:END -->
