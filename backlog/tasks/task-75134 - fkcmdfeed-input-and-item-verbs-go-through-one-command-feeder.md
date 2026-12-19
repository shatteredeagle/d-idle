---
id: TASK-75134
title: 'fkcmdfeed: input and item verbs go through one command feeder'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:10:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75128
  - TASK-75124
  - TASK-75130
priority: medium
ordinal: 69061000
card: "fkcmdfeed"
branch: agent/fkcmdfeed
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/dx-fkcmdfeed.md"
exclusive:
  - "fork-branch:dx-cmdfeed"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 21, 8 h, after fkverbfiles. FORK WORK (see fkline). Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each verb of families 9 and 10 builds its Command or client message in one fork-only file; the verb handlers only parse and reply
- [ ] #2 the golden input file passes on the build; the item-verb differential the fork already has (0 differences against the click path) is re-run and still 0
- [ ] #3 the record counts the upstream-owned files the family still touches
- [ ] #4 same-day push to the fork's private remote; commit cited only after git ls-remote
<!-- AC:END -->
