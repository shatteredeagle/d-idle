---
id: TASK-75134
title: 'fkcmdfeed: input and item verbs go through one command feeder'
status: Deferred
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
  - TASK-75130
priority: medium
ordinal: 69061000
card: "fkcmdfeed"
branch: agent/fkcmdfeed
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
partial: true
partial_reason: "AC2: item-verb differential has 3 differences at the parent too (not 0), golden input.txt 3 fails at the parent too"
result: "partial: fork tip ff1c0d9cd pushed (branch dx-cmdfeed); cmd_feed.hpp holds every Command of families 9 and 10; ctest of 11 verb tests passes; differential and golden input identical to the parent but not green (3 diffs, 3 fails); 5 upstream files still touched; not verified live"
evidence: "docs/probes/dx-fkcmdfeed.md; git ls-remote of the private remote, branch dx-cmdfeed = ff1c0d9cd; ctest -R 11 verb tests 100 percent; input_items_diff_d2d.py 3 differences both builds; d2ddet wirecheck -file input.txt same both builds"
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
- [x] #1 each verb of families 9 and 10 builds its Command or client message in one fork-only file; the verb handlers only parse and reply
- [ ] #2 the golden input file passes on the build; the item-verb differential the fork already has (0 differences against the click path) is re-run and still 0
- [x] #3 the record counts the upstream-owned files the family still touches
- [x] #4 same-day push to the fork's private remote; commit cited only after git ls-remote
<!-- AC:END -->
