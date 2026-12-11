---
id: TASK-67301
title: 'videonq: SlowViewer test keeps the nothing-queues assertions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T21:34:00Z'
labels:
  - watch
  - chore
milestone: m-19
dependencies: []
priority: medium
ordinal: 64605000
card: "videonq"
branch: agent/videonq
lane: next
verified: U
owns:
  - "internal/watch/videofps_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SlowViewer test asserts viewer channel cap 1 / len<=1 and missed >= in-sent-2
<!-- AC:END -->
