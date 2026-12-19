---
id: TASK-75108
title: 'srt6rerun2: T6 re-run #2 on main after lockstepclocks'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-19T15:57:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69037000
card: "srt6rerun2"
branch: agent/srt6rerun2
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/sr-p5-t6-rerun2.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follows docs/probes/sr-p5-t6-rerun.md. Docs only in the repo; runs headless on the lab (at most 3 d2d at once, nice 19).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 five same-seed headless runs (seed 23, 12,000 ticks, d2ddet compare -ignore state) on origin/main with lockstepclocks: verdict green or red with the first divergence tick and cause
- [ ] #2 if red: the first differing command and its source file:line, as card text for the bot lane; if green: the engine hash equal at every checkpoint
- [ ] #3 run-end save divergence (ticks 12151-12172) and the unhit wall reads tipMaxAge and LinkIdle: read and classified
<!-- AC:END -->
