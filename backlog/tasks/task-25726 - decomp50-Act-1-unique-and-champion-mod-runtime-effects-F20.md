---
id: TASK-25726
title: 'decomp50: Act 1 unique and champion mod runtime effects (F20)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T05:34:00Z'
labels:
  - d2d
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 25611000
card: "decomp50"
branch: agent/decomp50
lane: next
verified: U
result: "Trace written (docs/research/decomp50-act1-unique-mods-trace.md): FE blast V run, LE/CE/Cursed/Multishot V read, d2d deviation D1 (harmless), bot findings B1-B5, no PR candidate; not verified live."
owns:
  - "docs/research/decomp50-act1-unique-mods-trace.md"
  - "tools/emu/um50_blast.py"
  - "tools/emu/um50_data.py"
  - "tools/emu/um50_stats.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
F20 of act1-monster-fidelity-2026-12-04.md section 5 rank 9. Done when the trace is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with Q, D, B, drill recipe and matrix cell text
- [x] #2 Fire Enchanted blast run in game.exe code (V run)
<!-- AC:END -->
