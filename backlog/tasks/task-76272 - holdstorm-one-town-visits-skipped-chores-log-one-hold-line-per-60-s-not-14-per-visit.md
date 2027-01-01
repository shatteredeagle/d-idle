---
id: TASK-76272
title: 'holdstorm: one town visit''s skipped chores log one hold line per 60 s, not 14 per visit'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T09:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69558000
card: "holdstorm"
serves: "evidence"
no_milestone: "G1 Barbarian arm scan 2027-01-01"
branch: agent/holdstorm
lane: now
verified: U
owns:
  - "internal/bot/outcome.go"
  - "internal/bot/runner.go"
  - "internal/bot/outcome_hold_test.go"
result: "merged, not verified live: log-only hold storm throttled (one line per key per 60 s); journal counter unchanged; test on Sorceress and Barbarian"
evidence: "go test -p 1 -run Hold ./internal/bot"
exclusive: []
contracts: []
updated_date: '2027-01-01 17:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Barbarian G1 arms log 7-12k 'step refused ... hold=true' lines: each of ~665 town visits (about 10 s apart) logs one line per skipped chore (~14), because wakeFacts (gold/50, kit) changes between visits. Log-only: no sleep follows a hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Same hold key logs at most once per 60 s clock window even when wake facts change; journal counter still counts every refusal
- [x] #2 Test on Sorceress and Barbarian with a counting logger
<!-- AC:END -->
