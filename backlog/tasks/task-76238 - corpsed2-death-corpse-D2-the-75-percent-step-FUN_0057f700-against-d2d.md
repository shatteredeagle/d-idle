---
id: TASK-76238
title: 'corpsed2: death corpse D2, the 75 percent step (FUN_0057f700) against d2d'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T17:21:00Z'
updated_date: '2026-12-31T18:52:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69548000
card: "corpsed2"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/corpsed2
lane: next
verified: U
owns:
  - "docs/research/death-corpse-d2-trace.md"
result: "Finding, no PR candidate yet, trivial value. game.exe corpse step V run (240,000 cases): (told/100)x75 above 1,048,576; d2d told x 75/100 differs 70,606 and 70,344 of 120,000, 0 below. d2d side V read only. Not verified live."
evidence: "tools/emu/cd2_corpse_step.py gen/game/d2d seeds 1 and 7; docs/research/death-corpse-d2-trace.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Next pack pick rank 3 (docs/upstream/next-pack-pick-2026-12-23.md). Docs only. Done when the trace gives a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace names game.exe addresses and every claim is tagged V/D/S/I/U with how it was read
- [x] #2 d2d side read (file:line) and the deviation, if any, stated; verdict finding/PR candidate/clean
- [x] #3 preflight clean
<!-- AC:END -->
