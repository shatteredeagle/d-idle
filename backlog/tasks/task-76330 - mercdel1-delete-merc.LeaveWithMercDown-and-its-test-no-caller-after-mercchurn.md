---
id: TASK-76330
title: 'mercdel1: delete merc.LeaveWithMercDown and its test (no caller after mercchurn)'
status: Done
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
branch: agent/mercdel1
lane: next
verified: offline
result: "Deleted merc.LeaveWithMercDown and its assertion (TestWaitAndLeave renamed TestWaitForMerc). Verified offline, not live. Lines before/after: internal/merc/farm.go 81 -> 77, farm_test.go 154 -> 151. Knobs 0 before / 0 after (none added). Decision paths 0 / 0 (the function had no caller; git grep of *.go showed only its test). Doc mentions in docs/merc-wire.md and docs/mercchurn.md left for their owners."
evidence: "git grep LeaveWithMercDown -- *.go empty; gofmt clean; go vet ./internal/merc ./internal/combat ./cmd/d2bot; go test -p 1 ./internal/merc ok; GOOS=windows go vet ./internal/merc"
owns:
  - "internal/merc/farm.go"
  - "internal/merc/farm_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 16:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, after mercchurn (agent/mercchurn 7c0d08f950) merges. Delete LeaveWithMercDown (internal/merc/farm.go:79-81) and its assertions in farm_test.go:94 once nothing calls it (combat/mercfield.go:50 is the only caller and mercchurn removes it). Result must give before/after line counts, knobs before/after, paths before/after. No new knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 LeaveWithMercDown and its test deleted, build and tests green, line counts before/after in result
<!-- AC:END -->
