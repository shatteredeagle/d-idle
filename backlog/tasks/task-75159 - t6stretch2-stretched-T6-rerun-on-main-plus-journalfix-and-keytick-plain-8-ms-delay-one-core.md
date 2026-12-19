---
id: TASK-75159
title: 't6stretch2: stretched T6 rerun on main plus journalfix and keytick (plain, 8 ms delay, one core)'
status: Queued
assignee:
  - live-agent
created_date: '2026-12-19T21:27:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69081000
card: "t6stretch2"
branch: agent/t6stretch2
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/sr-p5-t6-stretch2.md"
exclusive: []
contracts: []
updated_date: '2026-12-19 23:42'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence before journalfix (journalsock, failed-state digest) and keytick (step after input) merge; the one-core divergence at game 2 tick 13785 is expected to remain until guardreg. Headless d2d, the lab worker host, nice 19, at most 2 at once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 five same-seed headless runs, 60000 ticks, autoloot on, seed 23: plain, one with D2DCTL_DELAY_MS=8 (over 10 wall minutes), one pinned to one core, compared with d2ddet compare and no -ignore state, on a bot built from main merged with agent/journalfix and agent/keytick
- [ ] #2 verdict identical to the end of all games, or the first divergence with record number, tick and the first differing command with file and line
- [ ] #3 the record lists the activities in the runs (areas, deaths, town trips) from the logs
<!-- AC:END -->
