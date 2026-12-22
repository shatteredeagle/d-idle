---
id: TASK-75388
title: 'stoponfight: door bench ends a lost first fight (stop_on boss_killed_or_death)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T16:31:00Z'
updated_date: '2026-12-22T17:42:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69230000
card: "stoponfight"
no_milestone: "door bench tooling, no milestone"
branch: agent/stoponfight
lane: next
verify: live
verified: U
result: "merged, not verified live: runner stop_on boss_killed_or_death (first death or board park of the boss chunk + stop_grace_s), doorbench.py record writes died, door rows switched; offline tests only"
evidence: "go test -p 1 ./internal/scenario ./cmd/d2scenario; bash tools/provingground/doorbench_test.sh; tools/preflight-local.sh"
controls: "free: offline tooling change, no measured run"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a door run with a death ends within StopGraceS and is recorded died"
owns:
  - "internal/scenario/"
  - "cmd/d2scenario/"
  - "tools/provingground/doorbench.py"
  - "tools/provingground/doorbench_test.sh"
  - "tools/provingground/scenarios/doorbench.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence docs/probes/catanav-7502-2026-12-22.md. Done when a door run with a death ends within StopGraceS and is recorded died.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 StopOn boss_killed_or_death: strict loader, first death or park of the boss chunk + StopGraceS ends the run
- [x] #2 doorbench.py record writes end=died, death 1, kill 0 for a first-fight loss; door rows use the new value
- [ ] #3 Live check: a door run with a death ends within StopGraceS and is recorded died (live check)
<!-- AC:END -->
