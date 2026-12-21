---
id: TASK-75257
title: 'queuespeed2: profile the merge queue timings and propose trims (hygiene preflight is 157 s)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T02:23:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69135000
card: "queuespeed2"
no_milestone: "follow-up of TASK-312 queuespeed"
branch: agent/board-1220n
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
verified: U
owns:
  - "docs/research/merge-queue-profile-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-312 goal (median gap under 90 s) not met: docs-only merges 2026-12-20 ran about 3 min apart, hygiene preflight about 157 s. Done when: the profile doc lists trims a, b, e and the new ones with seconds saved.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 timings of the last 24 h read from result.timings (mergeq list); trims proposed with expected seconds saved; none applied without owner go
<!-- AC:END -->
