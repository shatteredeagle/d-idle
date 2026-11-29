---
id: TASK-1183
title: 'upgrade-remake-trace: what game.exe keeps when the cube upgrades a base (G5)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:18:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - d2d
  - research
  - d2d-items
  - fidelity
milestone: m-7
dependencies:
  - TASK-1182
priority: high
ordinal: 560000
card: "upgrade-remake-trace"
lane: next
owns:
  - "docs/research/itemgen-oracle.md"
exclusive:
  - "fork-branch:itemgen-trace"
contracts: []
result: "keep list traced on fork branch itemgen-trace 6c09f378f (pushed): defence and durability redrawn, ethereal bonus lost, seed restarts from the fingerprint. Emulator and disassembly, not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
Gap doc section 2.3 (U1, U3): the fork copies an upgraded item and keeps the old defence; the fix (G5b) needs the keep list. Consumer: G5b upgrade-remake.
Done when: the keep list is traced, tagged, and pushed on the fork branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the trace of FUN_00557ab0 when the cube changes a base (what is redrawn, what is kept: defence, durability ratio, ethereal, sockets) is in the fork's docs/research/re/cube.md on fork branch itemgen-trace, pushed to the private remote
- [x] #2 each claim is tagged V (emulator run) or S, checked with the igo probe where it can run
<!-- AC:END -->
