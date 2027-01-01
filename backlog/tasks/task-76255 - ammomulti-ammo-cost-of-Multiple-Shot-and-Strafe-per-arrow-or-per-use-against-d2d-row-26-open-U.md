---
id: TASK-76255
title: 'ammomulti: ammo cost of Multiple Shot and Strafe (per arrow or per use) against d2d, row 26 open U'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T21:46:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69552000
card: "ammomulti"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/ammomulti
lane: next
verified: U
owns:
  - "docs/research/ammo-multishot-strafe-trace.md"
exclusive: []
contracts: []
result: "Finding: Multiple Shot and Strafe cost 1 ammo per use in game.exe (V read); d2d matches for Multiple Shot but spends none for Strafe and does not refuse at 0 ammo (D1). No PR candidate (no differential run). Docs only, not verified live."
evidence: "disasm of FUN_0056f7f0, 5db410, 5dacd0, 5dba40 on the worker host; d2d main read via tarball; docs/research/ammo-multishot-strafe-trace.md"
updated_date: '2027-01-01 01:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Open U in docs/decomp-queue.md row 26 (docs/research/decomp-row26-trace.md, sk_ammo.py cell). Coordinator asks: state the bot effect for the Amazon. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe ammo consumption for Multiple Shot / Strafe (FUN_0056ecb0 and the skill do path) named with addresses; d2d side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, with the Amazon bot effect stated (arrows used per cast, restock/shop cadence), oracle plan if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
