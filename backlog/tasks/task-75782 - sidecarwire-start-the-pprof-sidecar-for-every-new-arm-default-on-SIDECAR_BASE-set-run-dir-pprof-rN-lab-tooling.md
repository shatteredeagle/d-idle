---
id: TASK-75782
title: 'sidecarwire: start the pprof sidecar for every new arm (default on, SIDECAR_BASE set, run dir pprof-rN) (lab tooling)'
status: Verify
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
partial_reason: "wired and tested offline; AC #1 needs a live arm (registered process, pprof-rN, no orphan)"
result: "merged, not verified live: open box needs a live or lab run (A new arm started through andyrecert.sh gets a registered pprof_sidecar2.py process by default, SIDECAR_BASE s); closed by board-drift-1229d after a git check of the merge. Earlier result: wire.sh hook + wire_test.sh, called from andyrecert.sh run_one after mkdir W/out (fallback logs to run.log, never stops an arm); SIDECAR=0 opts out; not verified live"
verified: offline
evidence: "merge 8f57cac918 on origin/main changed files under the card owns (git diff --name-only 8f57cac918^1 8f57cac918); drift.py code D before; board-drift-1229d"
live_check: "A new arm started through andyrecert.sh gets a registered pprof_sidecar2.py process by default, SIDECAR_BASE set, run dir pprof-rN present, and no orphan after the arm ends (tools/agentreap.sh --list empty)"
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
