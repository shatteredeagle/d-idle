---
id: TASK-36700
title: 'decomp67: Act 1 to Act 2 hop, Warriv rows, caravan gate and the bot assumptions'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 36700000
card: "decomp67"
branch: agent/decomp67
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator, no game run)"
result: "docs/research/decomp67-act-hop-2026-12-10.md: Warriv's Go East row appears iff quest 6 bit 0 (the reward taken, word 0x2009), not word 7; rows run natively over all 65536 words (client FUN_004b19a0, server 0x38 via the dispatcher, said FUN_00595c60); the greeting resends the quest array so the first menu after the kill already has the row; word 7 is set on arrival, not at the kill; 0x38 has a 50 subtile box; d2d matches on the rules run; no PR candidate; bot B1 to B4 (the word-7 comments and table); offline, not verified live"
owns:
  - "docs/research/decomp67-act-hop-2026-12-10.md"
  - "tools/emu/hp_*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit e8c5a0427 (Merge agent/decomp67: Merge branch 'main' into decomp67); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Act 1 to 2 hop is the first thing the earned runs prove; the bot's reader assumes a Go East row gated on word 7. Done when: the trace doc carries a V run of the row logic and the caravan gate on game.exe, with d2d and bot compared.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
