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
branch: agent/sr-t6rerun
lane: now
verified: U
controls: TODO
owns:
  - "docs/probes/sr-p5-t6-rerun.md"
exclusive: []
contracts: []
result: "T6 re-run RED on main, divergence classified (not verified live in the game: headless d2d lockstep runs only). Cause 1 (allocator ticker) fixed: skill and stat spends at equal ticks in all five runs. First divergence now tick 4200 (tick 5 in one pair): wall-clock preset cache age (presetMaxAge 2 s, internal/d2dsrc/items.go) sends debug presets in some runs only. Next: Desk.fresh read-back polls 40+ times on a 150 ms wall sleep with a 6 s wall deadline (internal/points/desk.go). With both removed in a throwaway local build, all 48 checkpoints to tick 12000 equal in five runs with the engine state hash in every checkpoint; the runs then differ only at the run-end save (ticks 12151 to 12172). No fork change was needed (the d2d already has the hash verb). Doc: docs/probes/sr-p5-t6-rerun.md."
evidence: "pair.sh p6/p6h/p6i seed 23, 12000 ticks, 5 runs, d2ddet compare -ignore state; journal sha256 and commands in docs/probes/sr-p5-t6-rerun.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (ScenarioRunner continues; T6 first, then the Opus review, then the GH draft). lockstepalloc (TASK-75074, merged) moves the point auto-allocator from a wall-clock ticker to the lockstep pacer, the cause found by srt6 (docs/probes/sr-p5-t6-divergence.md). Re-run T6 of docs/probes/sr-p5-proof.md: five same-seed full-bot runs of 12,000 ticks (the first run uses the fork scenario runner and d2ddet in the private fork, branch scenario-runner), on a bot built from current origin/main, in PARALLEL if the lab pool allows (pool 12; ask lane-lab through the coordinator before using more than 5 slots), compared at every checkpoint with d2ddet; add the engine state hash to the journal checkpoint comparison if the fork supports it (a fork commit, pushed the same day to the private remote only). Classify any remaining divergence bot or engine with the first differing command, as srt6 did. Record: docs/probes/sr-p5-t6-rerun.md with commands, sha256 of outputs, V/U tags, fork commits on the private remote only. Result: green or the next cause.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 T6 re-run with five same-seed runs compared, divergence classified or none up to 12000 ticks
<!-- AC:END -->
