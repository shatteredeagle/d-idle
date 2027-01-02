---
id: TASK-76332
title: 'mercdel3: delete the no-op Fighter.SetMercWatch and mercWatchOff (after mercdel2)'
status: Verify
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
branch: agent/mercdel3
lane: next
verified: offline
result: "done: no-op Fighter.SetMercWatch and its comment deleted from internal/combat/fighter.go; git grep finds no other SetMercWatch or mercWatchOff in code (no field, mercfield_test.go had no use left). Lines before/after: fighter.go 1416/1412 (-4), mercfield_test.go 371/371; total 1787/1783. Knobs: 0 added, 0 removed. Paths: 2 owned files, 1 changed. Verified offline (gofmt, go vet combat/d2bot/boss, GOOS=windows vet combat, go test -p 1 combat); merged, not verified live; no behaviour change (no-op)."
evidence: "go vet ./internal/combat ./cmd/d2bot ./internal/boss; GOOS=windows go vet ./internal/combat; go test -p 1 ./internal/combat ok; git grep SetMercWatch|mercWatchOff in *.go empty"
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/mercfield_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 16:20'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, after mercdel2 (boss.go must stop calling SetMercWatch first). NOTE mixed card: internal/combat is hero lane by path; coordinator assigned it to lane-bot, coordinator to split or accept. Delete fighter.go SetMercWatch (~586-588) and the mercWatchOff field (line ~89) and the test use in mercfield_test.go:232-237. Result: before/after line counts. No new knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SetMercWatch and mercWatchOff deleted, internal/combat tests green (-p 1), line counts before/after in result
<!-- AC:END -->
