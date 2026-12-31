---
id: TASK-75168
title: 'tsdocs: docs no longer list the removed timescale:N container mode'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T23:08:00Z'
labels:
  - docs
  - chore
  - lane-ship
milestone: m-12
dependencies: []
priority: low
ordinal: 69088000
card: "tsdocs"
branch: agent/tsdocs
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
owns:
  - "docs/d2d-container/README.md"
  - "docs/d2d-container/design.md"
  - "docs/d2d-container-bot.md"
  - "docs/d2d-container/my-d2dbot.xml.draft"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision D7 (remove --time-scale); the entrypoint case was removed by dxshipcheck.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the four docs no longer mention timescale:N (README.md lines ~31 and ~88, design.md ~116 and ~122, d2d-container-bot.md ~15, my-d2dbot.xml.draft ~31); only realtime and lockstep remain
<!-- AC:END -->
