---
id: TASK-42100
title: 'decomp75: hop words, Meshif bit 0, Tyrael portal 566, per-difficulty offsets'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 42100000
card: "decomp75"
branch: agent/decomp75
lane: next
verified: offline
controls: "free: docs and tools/emu oracle scripts only (game.exe's own code under the emulator, no game)"
result: "docs/research/decomp75-hop-words-2026-12-10.md: Meshif's greeting (line 450, needs bit 4) sets quest 14 bit 0 via the chain Tyrael 302 -> Jerhyn 442 -> Meshif 450 (V run, 65536 words); Tyrael's greeting 20000 (word 26 bit 0, bit 9 clear) makes portal 566, the click enters, the menu row needs word 28 bit 0 and the server word 26 bit 0 (V run); red portal confirmed and persists per difficulty (decomp62 re-run); per-difficulty save and memory offsets; bot fixes F1 (task.go:160 Status(0)), F2, F3, F4 listed, bot-only; no d2d deviation proven, no PR candidate; not verified live"
owns:
  - "docs/research/decomp75-hop-words-2026-12-10.md"
  - "tools/emu/d75_q14.py"
  - "tools/emu/d75_sel14.py"
  - "tools/emu/d75_block.py"
  - "tools/emu/d75_row.py"
  - "tools/emu/d75_run.sh"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 13a029e97 (Merge agent/decomp75: Merge branch 'main' into decomp75); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the hop gate check left three questions open (what sets quest 14 bit 0, how the hero reaches Harrogath, the A3 to A4 portal) and the bot reads Normal in every difficulty. Done when: a trace doc answers them with V run tags, lists per-difficulty offsets and the exact bot fixes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with Q, D, B, offsets and drill recipe
- [x] #2 oracle scripts under tools/emu/d75_*
<!-- AC:END -->
