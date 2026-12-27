---
id: TASK-76009
title: 'nextunlockchip: Next unlock chip on the Live header'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-27T21:01:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69451000
card: "nextunlockchip"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/nextunlockchip
lane: next
verified: U
owns:
  - "ui/lib/panels/shell.dart"
  - "ui/lib/panels/unlocks.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A chip on the Live header: next unlock and progress (have n of m), reading GET /api/automation. unlocks.dart already shows locked rows; reuse its model. Open owner question (not blocking): locked rungs in advance versus hidden until revealed, default to what unlocks.dart shows today. Player outcome: you see what to earn next without opening Settings. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live header shows the next unlock with progress from GET /api/automation; widget test and golden; no rung literal in Dart
<!-- AC:END -->
