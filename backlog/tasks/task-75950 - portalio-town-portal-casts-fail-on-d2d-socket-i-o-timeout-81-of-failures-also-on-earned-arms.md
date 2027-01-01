---
id: TASK-75950
title: 'portalio: town portal casts fail on d2d socket i/o timeout (81% of failures; also on earned arms)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T03:29:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69430000
card: "portalio"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26j
lane: next
verified: U
partial: true
partial_reason: "card only, work not started"
result: "not started: card only"
owns:
  - "internal/town/portalverb.go"
  - "internal/combat/portalverb.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by lane-lab 2026-12-26 from stored logs. 'd2d town portal attempt failed': 1580 lines in 419 door-bench arena runs (3.77/run), 81% err 'context canceled (read unix @->.../d2d.sock: i/o timeout)', then 'town portal: use-item verb unavailable, clicking' (1.8/run, same timeout) and 'no town portal: taking the waypoint to town' (113). Reproduces on earned arms (mn3 Paladin 5-16 failed per arm, mn7 Sorceress 78 in 2 arms) at about 5-30x lower rate per game minute. Same family as the VOID shut-door no-portal loop (TASK-75937). Data and per-cause histogram: sent to lane-bot 2026-12-26; logs under the worker host door-bench dirs. Owner unclear between internal/town and internal/combat (both have portalverb.go); lane-bot triages.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the d2d socket i/o timeout during a town portal cast is explained and reduced (arena 3.7 failed attempts per run today)
- [ ] #2 lane-bot has the histogram
<!-- AC:END -->
