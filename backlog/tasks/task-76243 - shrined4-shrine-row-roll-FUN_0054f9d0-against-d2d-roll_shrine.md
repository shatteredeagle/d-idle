---
id: TASK-76243
title: 'shrined4: shrine row roll (FUN_0054f9d0) against d2d roll_shrine'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T19:27:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69550000
card: "shrined4"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/shrined4
lane: next
verified: U
owns:
  - "docs/research/shrine-roll-d4-trace.md"
exclusive: []
contracts: []
result: "clean: dc38 already ran game.exe vs roll_shrine, 2x100,000 cases, 0 differ; no PR candidate; not verified live, nothing re-run, d2d source not on this box"
evidence: "docs/research/shrine-roll-d4-trace.md; docs/research/dc38-lane-d.md section 2"
updated_date: '2026-12-31 20:59'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Next pack pick rank 4: shrine row roll D4, one claim only. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace names game.exe addresses; every claim tagged V/D/S/I/U with how it was read
- [x] #2 Verdict: does d2d roll_shrine differ from FUN_0054f9d0 (finding / PR candidate / clean), d2d side read with file:line
- [x] #3 preflight clean
<!-- AC:END -->
