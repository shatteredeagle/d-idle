---
id: TASK-44902
title: 'parksynth: synthetic checks of the 60-minute park (Neo checklist item 10)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T22:45:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 44201000
card: "parksynth"
no_milestone: "owner request 2026-12-10, one-off probe"
branch: agent/parksynth
lane: next
verified: offline
controls: none (tests and docs only)
owns:
  - "docs/probes/park-synthetic-2026-12-10.md"
  - "internal/bot/playcapsynth_test.go"
  - "internal/watch/playcapsynth_test.go"
  - "cmd/d2bot/playcapsynth_test.go"
exclusive: []
result: "Synthetic tests (fake clock, fake game view, in-process HTTP) pass for park at cap, banner and hint, waiting errands, tap reset, Resume; mutation checks fail as they should. Findings in docs/probes/park-synthetic-2026-12-10.md (hint cut at 120 chars; a chores trip can run queued errands while parked). No production change. Not run live."
contracts: []
evidence: "merged on origin/main, commit 4a22bc60d (Merge agent/parksynth: Merge branch 'main' into parksynth); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Synthetic tests for park at cap, waiting errands, tap reset, Resume, banner over HTTP
- [x] #2 Mutation check: tests fail when the behaviour is removed
- [x] #3 Probe doc lists promise, test, result, mismatches
<!-- AC:END -->
