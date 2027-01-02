---
id: TASK-76331
title: 'mercdel2: delete cmd/d2bot SetMercWatch calls and boss.Script.MercWatchOff (the rule they switch is gone)'
status: Done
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
branch: agent/mercdel2
lane: next
verified: offline
result: "done: MercWatch (d2bot), MercWatcher interface and its use in run.go, Script.MercWatchOff (script.go, Andariel in act1.go) and mercwatch_test.go deleted; Fighter.SetMercWatch untouched (mercdel3). Lines before/after: boss.go 647/634, run.go 1235/1232, script.go 211/202, act1.go 207/206, mercwatch_test.go 48/0; total 2348/2274 (-74). Knobs: 0 added, none removed (count unchanged); paths: 5 files -> 4 (test file deleted). Behaviour: Andariel is no longer exempt from the merc-down leave rule (the fighter rule itself goes in mercdel3); merged, not verified live."
evidence: "gofmt -l empty; go vet + go test -p 1 ./internal/boss ./cmd/d2bot ok; GOOS=windows go vet ./cmd/d2bot ./internal/boss ok; grep MercWatch cmd internal/boss empty"
owns:
  - "cmd/d2bot/boss.go"
  - "internal/boss/act1.go"
  - "internal/boss/run.go"
  - "internal/boss/script.go"
  - "internal/boss/mercwatch_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 15:57'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, after mercchurn merges; do BEFORE mercdel3. Delete cmd/d2bot/boss.go MercWatch (lines ~423-433, the a.g.f.SetMercWatch calls), boss.MercWatcher use in internal/boss/run.go:233, Script.MercWatchOff (script.go:194-196, act1.go:178 Andariel) and internal/boss/mercwatch_test.go. Result: before/after line counts, knobs and paths before/after. No new knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 MercWatch calls, MercWatchOff and its test deleted; go test -p 1 for internal/boss and cmd/d2bot green; line counts before/after in result
<!-- AC:END -->
