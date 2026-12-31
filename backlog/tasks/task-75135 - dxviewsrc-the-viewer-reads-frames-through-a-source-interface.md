---
id: TASK-75135
title: 'dxviewsrc: the viewer reads frames through a source interface'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
labels:
  - bot
  - chore
  - lane-api
milestone: m-8
dependencies: []
priority: low
ordinal: 69062000
card: "dxviewsrc"
branch: agent/dxviewsrc
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
owns:
  - "cmd/d2dview/frames.go"
  - "cmd/d2dview/frames_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 22, NOW but low value until fkdevctlopt's home moves, 3 h. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 frames.go exposes one interface (next frame with its sequence number and lease state); the shared-file frame feed is its only implementation; the mux and ring take the interface; a test fake proves the mux needs nothing else
- [ ] #2 no codec or pacing change (freeze: this is a seam only)
<!-- AC:END -->
