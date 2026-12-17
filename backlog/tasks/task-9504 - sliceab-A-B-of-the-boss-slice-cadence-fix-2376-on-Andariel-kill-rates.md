---
id: TASK-9504
title: 'sliceab: A/B of the boss slice cadence fix (#2376) on Andariel kill rates'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-07T18:22:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 6613000
card: "sliceab"
no_milestone: "follows gameclock probe"
branch: agent/sliceab
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/slice-ab-2026-12-07.md"
  - "data/seeds/heldout.d/sliceab.json"
partial: true
partial_reason: "A/B not run: M4 lab disk full, M1 over cap; blocked on the lab, see the probe doc"
result: "NOT RUN: #2376 merged 13:06 EST (merge commit dc731ef37, A = aea09fcd3), but the M4 Mac lab disk was full (about 110 MB free, 46 GB of old run dirs under maclab/runs) so every job died in the Go build with no space left on device; M1 over cap. No kill counts exist. Seeds registered, exact launch commands in docs/probes/slice-ab-2026-12-07.md. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: does game-time boss slicing (gameclock) change Andariel kill rates. Done when: A vs B per class reported.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seeds registered and arms A (aea09fcd3) and B (dc731ef37) run on one Mac host
- [ ] #2 Kills of 12 per class and arm with Wilson intervals in the probe doc
<!-- AC:END -->
