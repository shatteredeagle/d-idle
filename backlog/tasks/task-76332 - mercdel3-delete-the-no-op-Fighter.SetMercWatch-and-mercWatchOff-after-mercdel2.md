---
id: TASK-76332
title: 'mercdel3: delete the no-op Fighter.SetMercWatch and mercWatchOff (after mercdel2)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T20:37:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69569000
card: "mercdel3"
serves: "infra"
no_milestone: "mercchurn leftovers, deletions under the knob freeze"
branch: agent/mercleftovers
lane: next
verified: U
result: "not started: proposed deletion card, waits for mercchurn"
partial: true
partial_reason: "proposed, no code; starts after mercchurn merges"
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/mercfield_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, after mercdel2 (boss.go must stop calling SetMercWatch first). NOTE mixed card: internal/combat is hero lane by path; coordinator assigned it to lane-bot, coordinator to split or accept. Delete fighter.go SetMercWatch (~586-588) and the mercWatchOff field (line ~89) and the test use in mercfield_test.go:232-237. Result: before/after line counts. No new knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 SetMercWatch and mercWatchOff deleted, internal/combat tests green (-p 1), line counts before/after in result
<!-- AC:END -->
