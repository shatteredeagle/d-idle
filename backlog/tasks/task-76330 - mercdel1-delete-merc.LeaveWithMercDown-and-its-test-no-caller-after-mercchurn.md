---
id: TASK-76330
title: 'mercdel1: delete merc.LeaveWithMercDown and its test (no caller after mercchurn)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T20:36:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69567000
card: "mercdel1"
serves: "infra"
no_milestone: "mercchurn leftovers, deletions under the knob freeze"
branch: agent/mercleftovers
lane: next
verified: U
result: "not started: proposed deletion card, waits for mercchurn"
partial: true
partial_reason: "proposed, no code; starts after mercchurn merges"
owns:
  - "internal/merc/farm.go"
  - "internal/merc/farm_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, after mercchurn (agent/mercchurn 7c0d08f950) merges. Delete LeaveWithMercDown (internal/merc/farm.go:79-81) and its assertions in farm_test.go:94 once nothing calls it (combat/mercfield.go:50 is the only caller and mercchurn removes it). Result must give before/after line counts, knobs before/after, paths before/after. No new knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 LeaveWithMercDown and its test deleted, build and tests green, line counts before/after in result
<!-- AC:END -->
