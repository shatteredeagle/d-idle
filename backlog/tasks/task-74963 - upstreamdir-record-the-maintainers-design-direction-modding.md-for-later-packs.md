---
id: TASK-74963
title: 'upstreamdir: record the maintainer''s design direction (modding.md) for later packs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T16:46:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68970000
card: "upstreamdir"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/upstreamdirection
lane: now
verified: U
owns:
  - "docs/research/priorart/upstream-design-direction.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-17, PR #855 is left to close; later packs must respect the plan. Done when: note on branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 note says where the maintainer routes lockstep, debug setters, lab verbs and devctl verbs, with the source section
- [ ] #2 rule for packs: tooling and fork-only items are not upstream PRs; a fidelity claim never adds devctl verbs
<!-- AC:END -->
