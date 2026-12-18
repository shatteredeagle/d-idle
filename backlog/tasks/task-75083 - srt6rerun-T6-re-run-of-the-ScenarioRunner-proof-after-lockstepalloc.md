---
id: TASK-75083
title: 'srt6rerun: T6 re-run of the ScenarioRunner proof after lockstepalloc'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-18T20:38:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69028000
card: "srt6rerun"
branch: agent/srt6rerun
lane: now
verified: U
controls: TODO
owns:
  - "docs/probes/sr-p5-t6-rerun.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (ScenarioRunner continues; T6 first, then the Opus review, then the GH draft). lockstepalloc (TASK-75074, merged) moves the point auto-allocator from a wall-clock ticker to the lockstep pacer, the cause found by srt6 (docs/probes/sr-p5-t6-divergence.md). Re-run T6 of docs/probes/sr-p5-proof.md: five same-seed full-bot runs of 12,000 ticks (the first run uses the fork scenario runner and d2ddet in the private fork, branch scenario-runner), on a bot built from current origin/main, in PARALLEL if the lab pool allows (pool 12; ask lane-lab through the coordinator before using more than 5 slots), compared at every checkpoint with d2ddet; add the engine state hash to the journal checkpoint comparison if the fork supports it (a fork commit, pushed the same day to the private remote only). Classify any remaining divergence bot or engine with the first differing command, as srt6 did. Record: docs/probes/sr-p5-t6-rerun.md with commands, sha256 of outputs, V/U tags, fork commits on the private remote only. Result: green or the next cause.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 T6 re-run with five same-seed runs compared, divergence classified or none up to 12000 ticks
<!-- AC:END -->
