---
id: TASK-74875
title: 'pr29run: targeted run of playerdef_blk.py at fbr -35 plus the 200k negative arm, record the result'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-17T15:22:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: low
ordinal: 68959000
card: "pr29run"
no_milestone: "community PR check, lab"
branch: agent/pr29run
lane: parked
verified: U
controls: TODO
owns:
  - "docs/probes/pr29-negfbr-run.md"
exclusive: []
contracts: []
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-decomp suggests it settles D2b and the rate-0 case. Needs the worker host (game data, unicorn) and the PR's script from its branch. Read-only on the game. Done when: the record exists. Nothing is posted to GitHub.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/probes/pr29-negfbr-run.md records the run of tools/emu/playerdef_blk.py (PR 29) at fbr -35, holy 0, speed 64..99 and the full negative arm, with the diff counts; labelled V only if run on the worker host with game data
<!-- AC:END -->
