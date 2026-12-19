---
id: TASK-75108
title: 'srt6rerun2: T6 re-run #2 on main after lockstepclocks'
status: Done
assignee:
  - live-agent
created_date: '2026-12-19T15:57:00Z'
updated_date: '2026-12-19T16:12:00Z'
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
controls: "n/a: probe re-run, see the doc: one build, one seed, one host, headless"
result: "T6 GREEN on main: five same-seed headless runs (seed 23, 12,000 ticks) identical at 49 checkpoints incl. engine hash to tick 12252; only the run-end save tick differs (goroutine race after the stop). tipMaxAge is a real remaining wall read; LinkIdle is off by default. Verified headless on the P5 d2d, not in the live game."
evidence: "docs/probes/sr-p5-t6-rerun2.md; run dir det-p7 on the worker host: pair.sh p7 d2bot.p7 23 12000 PAR=3, d2ddet compare -ignore state"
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
- [x] #1 five same-seed headless runs (seed 23, 12,000 ticks, d2ddet compare -ignore state) on origin/main with lockstepclocks: verdict green or red with the first divergence tick and cause
- [x] #2 if red: the first differing command and its source file:line, as card text for the bot lane; if green: the engine hash equal at every checkpoint
- [x] #3 run-end save divergence (ticks 12151-12172) and the unhit wall reads tipMaxAge and LinkIdle: read and classified
<!-- AC:END -->
