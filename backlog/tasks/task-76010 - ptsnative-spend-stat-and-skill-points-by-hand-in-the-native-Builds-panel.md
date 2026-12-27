---
id: TASK-76010
title: 'ptsnative: spend stat and skill points by hand in the native Builds panel'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-27T21:02:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69452000
card: "ptsnative"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/ptsnative
lane: next
verified: U
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/lib/state/progress_model.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With Auto-spend off the player chooses the build: native stat and skill point spending in builds.dart using the existing points endpoints (check docs/autoalloc.md and the watch API). Player outcome: with Auto-spend off you choose the build yourself. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ui/lib/panels/builds.dart and ui/lib/state/progress_model.dart allow spending points when Auto-spend is off; tests and goldens
<!-- AC:END -->
