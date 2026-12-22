---
id: TASK-75396
title: 'ciqueue: why CI pending holds docs-only merges, and the hygiene-baseline red'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T17:40:00Z'
updated_date: '2026-12-22T18:56:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 69231000
card: "ciqueue"
no_milestone: "coordinator request 2026-12-22 queue throughput"
branch: agent/ciqueue
lane: next
verified: offline
result: "Cause is the NOWAIT_MAX=6 cap (6 distinct pending heads while main CI takes 14+ min), not a docs rule. Proposal: MERGEQ_NOWAIT_MAX=10 (owner daemon restart) or count docs-only heads as 0. hygiene-baseline exits 1 because the baseline is below today counts. Read-only, not applied; not verified live."
evidence: "mergeq.py nowait_decision; ~/.config/d2-mergeq/env; queue.jsonl pending items; gh run view 51122603577"
owns:
  - "docs/probes/mergeq-ci-pending-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read-only look at nowait_decision and the hygiene-baseline workflow. The change itself is an ops-repo env edit plus owner daemon restart.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Finding and the smallest safe change are written down with V/U tags (docs/probes/mergeq-ci-pending-2026-12-22.md)
<!-- AC:END -->
