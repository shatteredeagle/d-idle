---
id: TASK-75552
title: >-
  labsidecar: bring the lab sidecar into tools/provingground and add the stall
  dump pair (two debug=2 goroutine dumps 30 s apart, status read, d2dtrace
  counter pair)
status: Done
assignee:
  - live-agent
created_date: '2026-12-23T14:10:00Z'
updated_date: '2026-12-23T15:29:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69304000
card: "labsidecar"
no_milestone: "lab tooling follow-up of dumpinstr 75438 (live check needs lab arms without a fleet slot)"
branch: agent/labsidecar2
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (lab lane files bug cards only)"
result: "merged, not verified live; live: stall on a lab arm yields the dump pair"
evidence: "python3 -I tools/provingground/sidecar/test_sidecar.py (8 tests, fake listener and clock); bash -n start.sh"
owns:
  - "tools/provingground/sidecar/pprof_sidecar2.py"
  - "tools/provingground/sidecar/start.sh"
  - "tools/provingground/sidecar/test_sidecar.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the lab sidecar (pprof_sidecar2.py + start.sh) lives under ~/.cache/tick/sidecar, outside the repo; cmd/d2soak sidecar (dumpinstr 75438, -every 30s) polls a fleet server and cannot attach to lab arms, so tracker box #1 (stallroot3: zero mode-no-exit over 1216 s) and 75438 #1/#4 cannot be read on lab arms. Current lab sidecar facts (read 2026-12-23): reads the arm answer listener from the arm bot.log line 'ladder on ... answer', CPU-profiles 30 s at ~60 virtual min and on a stall trigger ('invariant mode-no-exit', a 'for=NNNs without progress' over 1216, or 30 virtual min with kills and xp unchanged), keeps the last 3 profiles, exits when results.json appears or the agentrun registration is gone; it hard-coded the 12-18 night dir until the local patch SIDECAR_BASE (env, default the 12-18 dir). Done when: the script and start.sh live under tools/provingground/sidecar/ (no home paths, no private hostnames: leakcheck), SIDECAR_BASE honoured, a run-dir guard (refuse a missing or non-matching arm dir, do not write into another arm), and on a stall trigger it writes TWO goroutine dumps (debug=2) 30 s apart, the status read, and the d2dtrace step/dump counter pair before and after, per 75438 #1-#3; offline test with a fake listener. Note: the 12-23 SXAM6214 arm already runs the old lab sidecar until this lands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sidecar and start.sh live in tools/provingground/sidecar/, SIDECAR_BASE honoured, run-dir guard, leakcheck clean
- [x] #2 stall trigger writes two debug=2 dumps 30 s apart + status read + d2dtrace counter pair; offline test with a fake listener
<!-- AC:END -->
