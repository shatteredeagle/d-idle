---
id: TASK-75495
title: 'd2dorphans: headless d2d engines outlive a killed d2ddet wirecheck or castdiff run (parent-death cleanup)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T04:07:00Z'
labels:
  - d2d
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69272000
card: "d2dorphans"
no_milestone: "found by lane-ops 2026-12-22 on the coordinator's orphan report"
branch: agent/d2dorphans
partial: true
partial_reason: "card only: the work goes to the lab lane (owns are lab paths)"
result: "not started: card only"
lane: next
verified: U
owns:
  - "cmd/d2ddet/wirecheck.go"
  - "tools/d2ddet/wirecheck.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on 2026-12-22 the coordinator found 8 orphaned d2d.current headless engines with ppid 1 (systemd --user): 1 from a castdiff run (input_cast_tp_diff_d2d.py, started 2026-12-21 23:56) and 7 from wirecheck runs (started 12:27 to 12:31 on 12-22, each still has its /tmp/wirecheck_* dir). Cause: engines get no parent-death signal; cmd/d2ddet/wirecheck.go startEngine only stops the engine on a normal return (stop(): Interrupt, 5 s, Kill) and has no signal handler, so a SIGKILL, a go test timeout panic or a killed wrapper leaves the engine, its socket dir and its HOME behind; the python castdiff test cleans up on SIGTERM only (finally) and not on SIGKILL. tools/d2ddet/wirecheck.sh does not wrap itself in tools/agentrun.sh (docs/probes/dx-wirelive.md only asks the caller to). Done when: killing the parent with SIGKILL leaves no d2d child, and a bare wirecheck.sh run is registered with a TTL.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cmd/d2ddet/wirecheck.go starts the engine so it dies with its parent: Linux Pdeathsig SIGKILL plus Setpgid, and a SIGINT/SIGTERM handler that runs engine.stop(); a test kills the parent and finds no d2d child
- [ ] #2 tools/d2ddet/wirecheck.sh re-executes itself under tools/agentrun.sh with a TTL when AGENTRUN_ON is unset (pattern: tools/d2ddet/pair.sh line 99); shell test for it
- [ ] #3 the fork test input_cast_tp_diff_d2d.py (private fork, lab lane) has the same hole on SIGKILL: its owner adds a parent-death guard or runs it only under agentrun
<!-- AC:END -->
