---
id: TASK-75257
title: >-
  queuespeed2: profile the merge queue timings and propose trims (hygiene
  preflight is 157 s)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T02:23:00Z'
updated_date: '2026-12-23T05:19:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69135000
card: "queuespeed2"
no_milestone: "follow-up of TASK-312 queuespeed"
branch: agent/queuespeed2
lane: next
result: "Profile doc written: 24 h stage timings from result.timings (50 timed items of 158 merged), existing trims a/b/e state, 8 proposed trims with seconds saved, all marked needs owner go; nothing applied; not verified live (docs only)"
evidence: "read the queue record and worker env on the worker host (read-only); docs/research/merge-queue-profile-2026-12-20.md"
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
- [x] #1 timings of the last 24 h read from result.timings (mergeq list); trims proposed with expected seconds saved; none applied without owner go
<!-- AC:END -->
