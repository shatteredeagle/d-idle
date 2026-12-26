---
id: TASK-75873
title: >-
  stallhot: the stall dump prints the full runner stack, flags a hot loop and
  repeats 3 dumps 10 s apart
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T04:37:00Z'
updated_date: '2026-12-26T08:34:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69401000
card: "stallhot"
no_milestone: "observability follow-up of stalldump2 75788 (lane-decomp ctrlsock-rootcause 2026-12-25)"
branch: agent/stallhot
lane: next
verify: live
verified: offline
result: "merged, not verified live: up to 3 full-stack stall dumps 10 s apart per episode, hotLoop flag from LateClock.LastStep (last lockstep step wall time); stallDumpMax 9 per run"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned arm with a long call: stall-*.txt shows the whole runner stack, three dumps 10 s apart, and 'hot loop' when the step counter advanced between dumps"
started: 2026-12-25
owns:
  - "internal/bot/stallwatch.go"
  - "internal/bot/stallwatch_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 -run 'Stall|DumpGoroutines|SchedWatch' ./internal/bot; go vet ./internal/bot
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-decomp final doc ~/.cache/tick/ctrlsock-rootcause-2026-12-25.md item 3: the stalldump2 dump (75788) printed only the runner's top frames, which in a hot loop of fast calls is always conn.Read, and one dump per episode could not tell a blocked call from a loop. Print the full runner stack, take 3 dumps 10 s apart per recurrence and tag hot loop when step progress advances. Files outside owns (e.g. the d2dctl counter export, core) STOP and name them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each stall episode writes up to 3 dumps 10 s apart (wall), with the FULL runner goroutine stack (not only the top frames) in the dump and the 'stall dump' log line; the dump header says hot loop true when the control-client call counter or d2d step count advanced between two dumps (read the counter the runner already has, else the d2dctl client call count if it is exported; say which)
- [x] #2 Pure test (injected wall clock and sink as in stallDump.Check): three dumps per episode, a hot-loop flag when the counter moves, none when it does not; stallDumpMax per run stays bounded
- [x] #3 go vet and go test -p 1 -run 'Stall' ./internal/bot pass
- [ ] #4 Live check: an Earned arm with a long call: stall-*.txt shows the whole runner stack, three dumps 10 s apart, and 'hot loop' when the step counter advanced between dumps (live check)
<!-- AC:END -->
