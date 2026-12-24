---
id: TASK-75418
title: 'cheatsrespec: docs/cheats.md says the debug respec fallback is inert unless hero.respec ships'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T18:28:00Z'
labels:
  - docs
  - chore
  - lane-core
dependencies: []
priority: low
ordinal: 69238000
card: "cheatsrespec"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/cheatsrespec
lane: next
verify: live
verified: U
result: "docs/cheats.md carries the sentence; claim re-read in code (V); no code, not live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none"
evidence: "merge 280d64306c of agent/cheatsrespec on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
owns:
  - "docs/cheats.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review 2026-12-18 section on write verbs: one edge, worth one sentence in docs/cheats.md. Row PR-low.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one sentence in docs/cheats.md: internal/d2dctl/respec.go falls back to the fork verb debug respec, needs capability hero.respec, which the packaged engine flags do not include, and measured runs refuse it
- [x] #2 capability and refusal lines re-read in the code (V) before the sentence is written
- [x] #3 Live check: none (live check)
<!-- AC:END -->
