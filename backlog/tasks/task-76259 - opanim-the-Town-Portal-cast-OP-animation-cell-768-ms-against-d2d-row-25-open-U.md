---
id: TASK-76259
title: 'opanim: the Town Portal cast OP animation cell (768 ms) against d2d, row 25 open U'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T23:07:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: low
ordinal: 69552000
card: "opanim"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/opanim
lane: next
verified: U
result: "Finding, no PR candidate: OP 768 ms is the portal object's open mode, not a hero cast; click path has no busy time; entering during OP in game.exe still U (oracle plan in trace). Docs only, not verified live."
evidence: "upstream PR 1054, travel.cpp:767-790, objects.md read; docs/research/portal-op-animation-trace.md"
owns:
  - "docs/research/portal-op-animation-trace.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 01:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Open U in docs/decomp-queue.md row 25 (docs/research/decomp-row25-trace.md: 768 ms OP animation cell; bot B2 portalCastMs). Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe OP animation length/frame data for the Town Portal cast named with addresses; d2d side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, with the bot effect (portalCastMs, busy waits), oracle plan if needed
- [x] #3 preflight clean
<!-- AC:END -->
