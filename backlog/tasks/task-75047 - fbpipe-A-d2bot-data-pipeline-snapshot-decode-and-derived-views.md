---
id: TASK-75047
title: 'fbpipe: A: d2bot data pipeline, snapshot decode and derived views'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T14:41:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: high
ordinal: 69014000
card: "fbpipe"
branch: agent/fbpipe
lane: now
verified: U
owns:
  - "docs/probes/fable-review-fbpipe-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Where each snapshot comes from and what is built from it (internal/d2dsrc decode, derived views: friendly sets, unit lists, display frames), what is rebuilt per tick or call, remaining allocations, buffer reuse and sharing, the GC pressure behind 39-46% mark workers. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
