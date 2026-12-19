---
id: TASK-75110
title: 'statemask: name the wall-dependent tokens of the state reply and mask only those'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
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
- [ ] #1 the differing tokens are listed from two raw state files
- [ ] #2 ReplyHash masks those tokens on screen= lines and nothing else, test with two recorded lines
- [ ] #3 a five-run compare without -ignore is equal on state
- [ ] #4 if a token is one the bot reads, it is a finding, not a mask
<!-- AC:END -->
