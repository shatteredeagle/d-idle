---
id: TASK-76331
title: 'mercdel2: delete cmd/d2bot SetMercWatch calls and boss.Script.MercWatchOff (the rule they switch is gone)'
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
ordinal: 69568000
card: "mercdel2"
serves: "infra"
no_milestone: "mercchurn leftovers, deletions under the knob freeze"
branch: agent/mercleftovers
lane: next
verified: U
result: "not started: proposed deletion card, waits for mercchurn"
partial: true
partial_reason: "proposed, no code; starts after mercchurn merges"
owns:
  - "cmd/d2bot/boss.go"
  - "internal/boss/act1.go"
  - "internal/boss/run.go"
  - "internal/boss/script.go"
  - "internal/boss/mercwatch_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, after mercchurn merges; do BEFORE mercdel3. Delete cmd/d2bot/boss.go MercWatch (lines ~423-433, the a.g.f.SetMercWatch calls), boss.MercWatcher use in internal/boss/run.go:233, Script.MercWatchOff (script.go:194-196, act1.go:178 Andariel) and internal/boss/mercwatch_test.go. Result: before/after line counts, knobs and paths before/after. No new knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 MercWatch calls, MercWatchOff and its test deleted; go test -p 1 for internal/boss and cmd/d2bot green; line counts before/after in result
<!-- AC:END -->
