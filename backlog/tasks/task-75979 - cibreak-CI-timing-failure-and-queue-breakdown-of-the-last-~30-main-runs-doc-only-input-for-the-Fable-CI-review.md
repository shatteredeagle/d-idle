---
id: TASK-75979
title: >-
  cibreak: CI timing, failure and queue breakdown of the last ~30 main runs (doc
  only, input for the Fable CI review)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T18:18:00Z'
updated_date: '2026-12-27T18:44:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 69441000
card: "cibreak"
no_milestone: "ops process doc, no milestone"
branch: agent/cibreak
lane: next
verified: U
result: "Doc written: per-job times of the last 30 main runs, 8 failures in 4.5 days (7 are tests needing game tables, 1 time-based flake), 2 checkout hangs hit the checks timeout, 9 of 30 runs were pending runs cancelled before starting, preflight vs CI repeat table, docs-only skip analysis, nowaitload unmerged. Read-only gh and local files, not verified live."
evidence: "gh run list/view (30 runs, 500-run failure window), ops events.jsonl and env, git log of agent/nowaitload"
owns:
  - "docs/process/ci-timing-breakdown-2026-12-27.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner popup 2026-12-27 via coordinator: timing breakdown first, then ONE Fable review of the CI (speed + resilience). Data via gh. Done when the doc is committed and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc has per-job wall times (checks, test, changes, ui) over the last ~30 main runs of .github/workflows/ci.yml, every claim tagged V or U
- [x] #2 Doc covers failure/flake history with causes, queue pile-up data (pending heads, MERGEQ_NOWAIT_MAX holds, merge ~2 min vs CI 14+ min), merge-queue preflight/gate repeats vs CI, docs-only skip-checks feasibility, state of ops branch agent/nowaitload
- [x] #3 No workflow or script changes; tools/preflight-local.sh clean
<!-- AC:END -->
