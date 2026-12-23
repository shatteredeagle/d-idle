---
id: TASK-75561
title: 'ladder2: upstream PR2 frame clock source + stepping pack, #855 draft'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T15:51:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69306000
card: "ladder2"
no_milestone: "decomp lane, outside the coordinator queue"
branch: agent/ladder2
lane: next
verified: U
owns:
  - "docs/research/pr-ladder2-frame-clock-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-23: proof bar for the 1.5 ladder is two-run identity + N=5 parallel identical runs + mutation tests instead of a game.exe differential.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 private fork branch with the injectable frame clock and 40 ms stepping, pushed to the private remote
- [ ] #2 two-run identity, N=5 parallel identity, >=2 mutants, upstream tests, pr_guard, tidy, default-path equivalence run
- [ ] #3 evidence pack with the #855 draft comment (not posted)
<!-- AC:END -->
