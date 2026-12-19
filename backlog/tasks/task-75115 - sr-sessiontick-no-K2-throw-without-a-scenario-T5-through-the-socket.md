---
id: TASK-75115
title: 'sr-sessiontick: no K2 throw without a scenario; T5 through the socket'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-19T16:35:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69044000
card: "srsessiontick"
branch: agent/srsessiontick
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/sr-sessiontick.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F8: apps/d2d/scenario_app.cpp:83 throws without a scenario; T5 ran with no socket. Fork work in ~/d2d-lab/fork (exclusive fork-branch). This repo owns only the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fork: a reach test that opens and closes the game menu under lockstep and steps on
- [ ] #2 five socket-stepped scenario runs equal to the five auto-run ones
- [ ] #3 fork commit pushed to the fork's private remote the same day, cited by sha in the doc
<!-- AC:END -->
