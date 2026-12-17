---
id: TASK-8720
title: 'navroot: why nav keeps breaking, root-cause review and proposal'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T17:30:00Z'
updated_date: '2026-12-07T17:30:00Z'
labels:
  - research
  - docs
  - lane-bot
dependencies: []
priority: medium
ordinal: 734100
card: "navroot"
no_milestone: "owner question 2026-12-07, docs only"
branch: agent/navroot
lane: next
verified: offline
owns:
  - "docs/research/nav-root-cause-2026-12-07.md"
evidence: "git log of main since 2026-10-26 (111 merges touch internal/nav, d2dworld, d2map), nav failure lines counted in 858 bot logs, earned runs 2604, 2605, sorc 2710, code read at origin/main 293c475f9"
result: "docs/research/nav-root-cause-2026-12-07.md: five recurring failure classes, verdict one systemic weakness (transitions are not first-class: no transition table, no replan from any level, per-mechanism heuristics, coverage of one route), proposal T1 to T5 with effort and order, three measurements first. Docs only, nothing verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked why nav keeps having one-off issues. Done when: a doc with a failure taxonomy, a verdict with evidence for and against, a proposal with effort and order, and what to measure first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Taxonomy table of nav failure classes with fix counts, log counts and recurrence across the five acts
- [x] #2 Verdict systemic or independent, with V and S tagged evidence for and against
- [x] #3 Proposal with effort in agent-hours and order, and the first measurements
<!-- AC:END -->
