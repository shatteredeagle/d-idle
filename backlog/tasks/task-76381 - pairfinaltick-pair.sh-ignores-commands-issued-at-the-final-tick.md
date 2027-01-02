---
id: TASK-76381
title: 'pairfinaltick: pair.sh ignores commands issued at the final tick'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T22:49:00Z'
labels:
  - d2d
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69568000
card: "pairfinaltick"
serves: "infra"
no_milestone: "decision-tree review phase 0"
branch: agent/pair-finaltick
lane: next
verified: U
result: "merged, not verified live: pair.sh --compare ignores commands whose tick equals the final tick (highest tick of either journal); earlier ticks strict; a journal with nothing before it stays REFUSED (exit 3). Offline cases final-tick-ignored, before-final-strict, only-final-tick in pair_test.sh."
evidence: "bash tools/d2ddet/pair_test.sh (all ok)"
partial: true
partial_reason: "offline only; the lab lane reruns the live same-binary pair 5x"
owns:
  - "tools/d2ddet/pair.sh"
  - "tools/d2ddet/pair_test.sh"
  - "backlog/tasks/task-76268*"
exclusive: []
contracts: []
updated_date: '2027-01-02 09:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: live pair seed 23 differed at the last tick (5001: debug states vs cmd use 13), a cutoff race. Done when: the commands-only compare stops at the last full tick.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pair.sh --compare ignores commands at the final tick, keeps earlier ticks strict, offline cases in pair_test.sh pass
<!-- AC:END -->
