---
id: TASK-75076
title: 'corpseolder: reset for the dressed body after a second death'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
updated_date: '2026-12-18T20:46:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies:
  - TASK-75075
priority: low
ordinal: 69024000
card: "corpseolder"
branch: agent/corpseolder
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): older dressed body case: offline two-class test (five cases each) is the proof; the live trigger (a second death with the first body still unrecovered) was not searched in the logs (log marker \"corpse: the gear is on an older body\" exists), so live is U. The common reset-first path it extends ran 2388 times (75075). Original result: merged, not verified live (offline two-class test only; the lab check is a second death followed by a reset for the older body)"
evidence: "go test -p 1 ./internal/bot -run TestResetFirstForOlderDressedBody (Paladin, Sorceress; five cases each); cleanup 2026-12-20: go test -run TestResetFirstForOlderDressedBody ./internal/bot at merge; merge 445f6c7097 (agent/corpseolder)"
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D) and review E (fblab); owner answer 2026-12-18: coordinator picks. Finding F5 (V): after a second death the gear stays in the field (7 cases per three runs, death.go:527). Acceptance: a naked hero whose newest body is empty and whose death log holds a younger-than-limit unretrieved body with gear resets for it; two-class test; no reset when no such body exists. Same file as corpseorder: land after it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 reset for the dressed older body, two-class test
<!-- AC:END -->
