---
id: TASK-25725
title: >-
  decomp49: Fallen pack integration (rally, group corpse search, raise outcome)
  game.exe vs d2d
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T05:33:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 25611000
card: "decomp49"
branch: agent/decomp49
lane: next
verified: U
result: "docs/research/decomp49-fallen-pack-raise-trace.md: non-unique Fallen Shaman raises own-minion corpses at any distance in game.exe (FUN_005dc380 linear <= aip4 squared; V run 3,844 of 3,844) vs d2d 24 subtile Euclid (3,256 differ, d2d side V read); rally reaches dead members and a raise keeps command and links (V run); raise mode S1 about 32 frames; usability mask 0x3c01 closes decomp9 D3; no PR candidate (d2d side not callable); offline, not verified live"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp49-fallen-pack-raise-trace.md"
  - "docs/research/data/decomp49-raise-run.txt"
  - "tools/emu/dp49_dis.sh"
  - "tools/emu/dp49_raise.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
act1-monster-fidelity-2026-12-04 section 6 ranks 4 and 5: L12 pack integration and F2 raise outcome. Done when the trace is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc written with Q, D, B, drill recipe, matrix text
- [x] #2 V run differential (dp49_raise.py) recorded
<!-- AC:END -->
