---
id: TASK-1233
title: 'nav-tele-info: first Teleport hop per level logs at info'
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T12:05:00Z'
updated_date: '2026-11-30T00:26:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 582000
card: "nav-tele-info"
lane: now
ship: on
evidence: TestTeleportFirstHopPerLevelLogsAtInfo; docs/probes/sorceress-proof-2026-11-29.md section 2 (attribution gap)
owns:
  - "internal/nav/teleport.go"
  - "internal/nav/nav.go"
  - "internal/nav/teleport_infolog_test.go"
exclusive: []
contracts: []
result: "Done offline (TestTeleportFirstHopPerLevelLogsAtInfo, nav short tests green): the first Teleport hop that moved in a level logs nav teleport at info with a level attribute, later hops stay debug. Not yet seen in a live log: no Sorceress reached Teleport (clvl 18) in the proof runs."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: a successful Teleport hop logged only at debug, so a Proving Ground log (info) cannot show that Teleport was used (Sorceress proof P3). Done when: one info line per level with a hop, d22 hop counters unchanged (same message, same one line per hop).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The first hop that moved in a level logs nav teleport at info (level attr), later hops stay debug, one line per hop either way
- [x] #2 Unit test with an info-level logger
<!-- AC:END -->
