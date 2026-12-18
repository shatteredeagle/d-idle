---
id: TASK-75048
title: 'fbloops: B: d2bot loops, timing and scheduling'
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
card: "fbloops"
branch: agent/fbloops
lane: now
verified: U
owns:
  - "docs/probes/fable-review-fbloops-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Goal loop and runner.step (31-50% of samples), sweepPass (about 25%), LateClock.Sleep (21% while fighting), poll rates and tickers, scanSaves every 30 s, work done every tick that could run on change, and what must stay as is for lockstep and clock semantics. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
