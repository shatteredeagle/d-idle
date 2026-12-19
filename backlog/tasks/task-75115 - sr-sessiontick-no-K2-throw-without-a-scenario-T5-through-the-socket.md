---
id: TASK-75115
title: 'sr-sessiontick: no K2 throw without a scenario; T5 through the socket'
status: Done
assignee:
  - live-agent
created_date: '2026-12-19T16:35:00Z'
updated_date: '2026-12-19T17:32:00Z'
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
controls: "free: same scenario files, same data, same host; the variable is the build (fix on or off) and the stepping path (socket or auto-run); the doc names every command and sha"
owns:
  - "docs/probes/sr-sessiontick.md"
exclusive:
  - "fork-branch:sr-sessiontick"
contracts: []
result: "F8 fixed on fork branch sr-sessiontick (63100bb9e): no K2 throw without a scenario; reach test sr_sessiontick_d2d. The game-menu pause itself does not reach the throw (GameClock pauses); lockstep off/on does, and ended the process before the fix. Five socket-stepped runs equal the five auto-run ones for p5a and p5b. Verified headless on d2d, not in the live game."
evidence: "docs/probes/sr-sessiontick.md; fork private remote refs/heads/sr-sessiontick 63100bb9e176bb60181731aa6f7a89c3f96d69ae"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F8: apps/d2d/scenario_app.cpp:83 throws without a scenario; T5 ran with no socket. Fork work in ~/d2d-lab/fork (exclusive fork-branch). This repo owns only the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fork: a reach test that opens and closes the game menu under lockstep and steps on
- [x] #2 five socket-stepped scenario runs equal to the five auto-run ones
- [x] #3 fork commit pushed to the fork's private remote the same day, cited by sha in the doc
<!-- AC:END -->
