---
id: TASK-75110
title: >-
  statemask: name the wall-dependent tokens of the state reply and mask only
  those
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
updated_date: '2026-12-19T17:20:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69039000
card: "statemask"
branch: agent/scjournal
lane: next
verified: U
result: "done: sfx= and music_old= are the only wall-dependent state tokens beyond cam/clock, neither read by the bot, both masked on screen= lines; five-run compare without -ignore is equal on state (s5, 48 checkpoints to tick 12002); headless d2d, not an earned game run"
evidence: "docs/probes/sr-state-tokens.md; go test -p 1 ./internal/d2dctl; pair.sh s5 (5 runs, seed 23, 12000 ticks) + d2ddet compare; commits d4f031475 c11b33775"
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
  - "docs/probes/sr-state-tokens.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F2 (docs/probes/fable-review-scenariorunner-2026-12-19.md): state reply differs on 6976 of 6986 reads in det-p7 A vs B; -ignore state hides the whole verb.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the differing tokens are listed from two raw state files
- [x] #2 ReplyHash masks those tokens on screen= lines and nothing else, test with two recorded lines
- [x] #3 a five-run compare without -ignore is equal on state
- [x] #4 if a token is one the bot reads, it is a finding, not a mask
<!-- AC:END -->
