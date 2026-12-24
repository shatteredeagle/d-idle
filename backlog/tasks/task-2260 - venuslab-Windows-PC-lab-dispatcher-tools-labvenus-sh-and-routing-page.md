---
id: TASK-2260
title: 'venuslab: Windows PC lab, dispatcher tools/labwin.sh and routing page'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 760000
card: "venuslab"
no_milestone: "ops request of 2026-12-05 (move lab work off the worker host)"
branch: agent/venuslab
lane: next
verified: live
owns:
  - "tools/labwin.sh"
  - "tools/labvenus.sh"
  - "tools/winlab/**"
  - "docs/process/lab-routing-2026-12-05.md"
  - "data/seeds/heldout.d/venuslab.json"
  - "backlog/tasks/task-2261 *"
  - "backlog/tasks/task-2262 *"
  - "backlog/tasks/task-2263 *"
  - "backlog/tasks/task-2264 *"
evidence: "tools/winlab/pg-winlab-test.sh ok (offline); PC lab: tools/labwin.sh run bossarena -class Paladin -axis level -values 17 -gear T10 -merc on -attempts 1 -seed 9701 ran end to end (Andariel killed, runner GREEN, writes after start 0), same seed twice on the PC lab and once on the worker host: same map hashes, same outcome class; labrun BUILDER go test -p 1 ./internal/plandata exit 0 (12 s)"
result: "tools/labwin.sh (run, status, tail, cancel, fetch, sync-corpus, setup; exit 75 when busy), tools/winlab/pg-winlab.sh (Linux side, 3 slots, nice 19, 6 cores), capacity-winpc.ps1 (owner guard) and watch-winpc.ps1 (owner watchdog), seed 9701 registered, docs/process/lab-routing-2026-12-05.md (job class to host, builder Go route, twin table). Verified live on the PC lab and the builder; the M1 and M4 were full for the whole session (exit 75 shown), so the M1 smoke row did not run."
exclusive: []
contracts: []
controls: "same seed 9701, same row, same bot source, same engine bytes (worker host and the PC lab) or the host's native build (Macs); host role in RUN.txt; no setup write after the start (the runner says no_writes); one run per host, not a sample"
partial: true
partial_reason: "closed Done with acceptance box(es) #4 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the worker host ran at load 49 on 16 cores with 15 agents. Done when: a Linux lab on the owner's Windows PC runs Proving Ground rows through tools/labwin.sh (max 3 slots, nice 19, owner guard and watchdog), one boss-arena smoke row ran end to end there and was compared with another host, the Go route on the builder is verified, and docs/process/lab-routing-2026-12-05.md says which job goes where.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Lab on the PC set up, dispatcher with run/status/tail/cancel/fetch/setup, exit 75 when busy
- [x] #2 Smoke row with registered seed 9701 ran end to end on the PC lab and was compared with a second host
- [x] #3 Go test and vet route on the builder verified and written down with the exact commands
- [ ] #4 Live check: one short arena row ran on the M1 (tools/labmac.sh run --host m1; the M1 was full all session, exit 75)
<!-- AC:END -->
