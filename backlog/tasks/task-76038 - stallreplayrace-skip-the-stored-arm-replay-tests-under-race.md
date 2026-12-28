---
id: TASK-76038
title: 'stallreplayrace: skip the stored-arm replay tests under -race'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T01:31:00Z'
updated_date: '2026-12-28T01:36:00Z'
labels:
  - bot
  - bug
  - lane-lab
milestone: m-22
dependencies: []
priority: medium
ordinal: 69462000
card: "stallreplayrace"
serves: "infra"
branch: agent/stallreplayrace
lane: next
verified: U
result: "TestStallReplayStoredArms and TestStallV2ReplayStoredArms (the only two cmd/d2scenario tests that read ~/.cache/andyrecert, both already skip when logs or zstd are absent) now also skip under the race detector via new raceEnabled flag files; plain they pass in 88 s and 87 s. Cause found by reading the gate log, not reproduced under gate load. Test-only; not verified live."
evidence: "go test -count=1 -p 1 -run 'TestStall(V2)?ReplayStoredArms' ./cmd/d2scenario: PASS 88.00s and 86.50s; same with -race: SKIP both, ok 1.1s; go vet plain and -race clean; gate log ~/.cache/d2-mergeq/last-fail-4518.log"
owns:
  - "cmd/d2scenario/stall_test.go"
  - "cmd/d2scenario/race_on_test.go"
  - "cmd/d2scenario/race_off_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Merge gate go-race timed out at 20m in cmd/d2scenario on TestStallV2ReplayStoredArms (zstd replay of ~131 host logs under -race, load1 26). Done when both host-log replays skip under -race.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestStallReplayStoredArms and TestStallV2ReplayStoredArms skip under the race detector; both still skip when the logs or zstd are absent
<!-- AC:END -->
