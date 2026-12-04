---
id: TASK-1622
title: 'whymvp1: decision journal log lines, d2why report and the absence watchdog rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T14:21:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 733000
card: "whymvp1"
no_milestone: "follows whyreview (TASK-1620), same initiative"
branch: agent/whymvp1
lane: next
ship: on
evidence: journal log lines in the bot log; d2why output on a lab log; invariant boss-gate-unevaluated|boss-killed-outside-chunk|gate-flapping lines
verified: U
owns:
  - "cmd/d2why/main.go"
  - "cmd/d2why/main_test.go"
  - "internal/journal/journal.go"
  - "internal/journal/reduce.go"
  - "internal/journal/report.go"
  - "internal/journal/journal_test.go"
  - "internal/journal/testdata/degraded.jsonl"
  - "internal/journal/testdata/journal.jsonl"
  - "internal/journal/testdata/degraded.report.golden"
  - "internal/journal/testdata/degraded.whynot.golden"
  - "internal/journal/testdata/journal.report.golden"
  - "internal/bot/journal.go"
  - "internal/bot/journal_test.go"
  - "internal/bot/invwatchdog.go"
  - "internal/bot/explain.go"
  - "internal/bot/invariants.go"
  - "internal/bot/runner.go"
  - "internal/bot/observe.go"
  - "internal/bot/actgate.go"
  - "internal/questboard/journal.go"
  - "internal/questboard/journal_test.go"
  - "internal/questboard/auto.go"
  - "docs/journal.md"
  - "docs/invariants.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Journal log lines at the four events (decision, refusal, board run, auto-start hold), changes only, schema in docs/journal.md
- [ ] #2 cmd/d2why reduces a file or a live tail: final state, held-back timeline, game-time profile, why-not answer; degraded mode on pre-journal logs says so
- [ ] #3 Watchdog invariant rows boss-gate-unevaluated, boss-killed-outside-chunk, gate-flapping with GapSec and rows in docs/invariants.md
- [ ] #4 Tests for two heroes/bosses, golden d2why outputs, go vet and package tests pass
- [ ] #5 One short accelerated lab run shown through d2why (live check, may stay open)
<!-- AC:END -->
