---
id: TASK-75465
title: 'fixred-dualwire: leveler dual-wire tests skip without game tables (main CI red)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T23:10:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69251000
card: "fixred-dualwire"
branch: agent/fixred-dualwire
lane: next
verify: live
fixes: main-red
verified: offline
result: "merged, not verified live: all 3 table-dependent tests in dualwire_test.go skip via gear.Available(); tables present here so they ran and passed; skip path itself not exercised"
evidence: "go test -p 1 ./internal/leveler ok; go vet ok; gofmt clean; main CI check pending (live check #2 open); merge 5880a7c538 of agent/fixred-dualwire on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): D2_TABLES_DIR=<empty dir> go test -short -run ChooseGearSecondWeapon ./internal/leveler: SKIP not panic; full -short ./internal/leveler ok with tables; merge 5880a7c538"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "main CI test job on the merge of this branch passes (internal/leveler no longer panics without tables)"
started: 2026-12-22
owns:
  - "internal/leveler/dualwire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Main CI red since 18:09: run 51189315878 job test, panic gear: tables not extracted at internal/leveler/dualwire_test.go:16, from commit 50e2dc1100 (barbduals-wire). CI has no game data. Pattern: internal/town/starter_test.go uses gear.Available().
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestChooseGearSecondWeapon and TestChooseGearSecondWeaponSkipsStackable (and any other table-dependent test in dualwire_test.go) skip via gear.Available() when tables are not extracted, run unchanged when they are; go test -short -count=1 ./internal/leveler passes with and without D2 tables
- [x] #2 Live check: main CI test job on the merge of this branch passes (internal/leveler no longer panics without tables) (live check)
<!-- AC:END -->
