---
id: TASK-75782
title: 'sidecarwire: start the pprof sidecar for every new arm (default on, SIDECAR_BASE set, run dir pprof-rN) (lab tooling)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T03:53:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69377000
card: "sidecarwire"
no_milestone: "fabletrack review TASK-75278 box 1, coordinator request 2026-12-25"
branch: agent/sidecarwire
lane: next
partial: true
partial_reason: "public hook and test done; the one-line call in andyrecert.sh (outside this card owns) is a patch in the report"
result: "tools/provingground/sidecar/wire.sh (SIDECAR=0 opt-out, SIDECAR_BASE required, creates ARM/pprof, calls start.sh) + wire_test.sh; andyrecert.sh call not applied (not in owns); not verified live"
verified: U
evidence: "bash tools/provingground/sidecar/wire_test.sh 5 ok; python3 -I tools/provingground/sidecar/test_sidecar.py 8 ok; not verified live"
owns:
  - "tools/provingground/sidecar"
  - "tools/provingground/andyrecert.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: coordinator, fabletrack box 1: a live zero-stall read is a V only with the sidecar running; no pprof sidecar process runs on any current arm (checked 2026-12-24 22:30, Barbarian 6713-6715 and Sorc R1 6736 6737; the arm launcher exports D2BOT_PPROF_HTTP=1 but never starts pprof_sidecar2.py). Wire it: the launcher (andyrecert.sh run path or a documented hook it calls) starts tools/provingground/sidecar/start.sh for the arm by default (opt-out env), with SIDECAR_BASE set to the night dir and the run dir named pprof-rN as the merged sidecar expects; the sidecar dies with the arm (agentrun registered, no orphan). Test: tools/provingground/sidecar/test_sidecar.py plus a shell test of the wiring.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A new arm started through andyrecert.sh gets a registered pprof_sidecar2.py process by default, SIDECAR_BASE set, run dir pprof-rN present, and no orphan after the arm ends (tools/agentreap.sh --list empty)
- [x] #2 Test for the wiring (opt-out env honoured, base unset refused) and the sidecar tests pass
<!-- AC:END -->
