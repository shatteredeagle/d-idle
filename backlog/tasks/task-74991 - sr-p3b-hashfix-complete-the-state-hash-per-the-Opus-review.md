---
id: TASK-74991
title: 'sr-p3b-hashfix: complete the state hash per the Opus review'
status: Proposed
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
verified: U
partial: true
partial_reason: "the 22 other quest records of World and a list of smaller members are still not hashed (named in the record and the fork doc); the config switches are not in the header; Act 1 scenarios only"
result: "P3b done in the private fork (tip e4455c551 on the private remote): review fixes 1-6 and most of 7 (GroundItem timed/asleep, the four Spawning generators and room seeds, the levels' own unit seeds and rolls, a spawn section, found_uniques, size guards on 16 structs, the Monster, Missile, Hero, Pet, UnitState::brain and Act 1 quest gaps, stocks and hire lists); 548 mutation cases over 11 sections, 0 failures; controls (heap, clock origin, other seeds, moved command) pass; five parallel processes identical on both tiers with new digests; found the process-wide death counter; session vs world hash difference isolated (hero item seeds, quest clock). Offline, not a live game run"
evidence: "docs/probes/sr-p3b-hashfix.md; fork test_sr_p3_statehash 548 cases 0 failures, ctest -R sr_p|scenario_not|test_world_determinism 7 of 7, five-process digests in the record"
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
