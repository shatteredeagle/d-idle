---
id: TASK-76255
title: 'ammomulti: ammo cost of Multiple Shot and Strafe (per arrow or per use) against d2d, row 26 open U'
status: Proposed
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Open U in docs/decomp-queue.md row 26 (docs/research/decomp-row26-trace.md, sk_ammo.py cell). Coordinator asks: state the bot effect for the Amazon. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 game.exe ammo consumption for Multiple Shot / Strafe (FUN_0056ecb0 and the skill do path) named with addresses; d2d side read with file:line; every claim tagged V/D/S/I/U
- [ ] #2 Verdict finding / PR candidate / clean, with the Amazon bot effect stated (arrows used per cast, restock/shop cadence), oracle plan if a differential is needed
- [ ] #3 preflight clean
<!-- AC:END -->
