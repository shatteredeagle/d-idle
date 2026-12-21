---
id: TASK-74991
title: 'sr-p3b-hashfix: complete the state hash per the Opus review'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T21:48:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 68984000
card: "sr-p3b-hashfix"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p3b-hash
lane: now
epic: epic-scenariorunner
verified: offline
result: "P3b done in the private fork (tip e4455c551): review fixes 1 to 6 and most of 7, 548 mutation cases 0 failures, five parallel processes identical on both tiers. Known remaining gaps (22 other World quest records, smaller members, config switches not in the header, Act 1 scenarios only) are listed in docs/probes/sr-p3b-hashfix.md and in the claim limits of docs/probes/sr-fable-review-2026-12-20.md. Closed by backlog cleanup 2026-12-20 (its one box ticked). Offline, not a live game run."
evidence: "docs/probes/sr-p3b-hashfix.md; fork test_sr_p3_statehash 548 cases 0 failures, ctest -R sr_p|scenario_not|test_world_determinism 7 of 7, five-process digests in the record"
controls: "free: offline mutation and five-process checks of the fork hash, conditions in docs/probes/sr-p3b-hashfix.md"
owns:
  - "docs/probes/sr-p3b-hashfix.md"
exclusive:
  - "fork-branch:scenario-runner"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
P3b: fixes from docs/probes/sr-p3-hash-review.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fixes 1-6 done with mutation cases; controls and 5-process checks re-run on both tiers
<!-- AC:END -->
