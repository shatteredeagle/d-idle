---
id: TASK-75454
title: 'hashclassdata: config hash covers classdata (CFG, proposal only)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T21:48:00Z'
labels:
  - ops
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 69245000
card: "hashclassdata"
no_milestone: "single proposal doc"
branch: agent/hashclassdata
lane: next
verify: live
verified: offline
result: "proposal doc written, no code, no hash change; awaits coordinator approval (not verified live: V findings by effcfg runs on exported trees)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "after approval and the code card: effcfg --app prints a new hash that moves on a classdata edit; one commit moves gates.json"
owns:
  - "docs/probes/hash-classdata-2026-12-22.md"
exclusive: []
contracts: []
evidence: "go run ./cmd/effcfg --app and --digest --short on f9879ed55b^ and f9879ed55b: 39f8bed6fe65 both, digest 8ee5d2aa465f vs 7b96af92a75a"
lane_note: "owner approved 2026-12-28 (drift triage Q18): hash classdata into the effective config hash; ONE commit re-pins every pin; schedule between nights; merge ALONE; code card classhash (TASK-76114)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CFG by nature: proposal only, ask the coordinator before code. effcfg tables_hash covers plandata only, so a classdata edit (f9879ed55b) leaves the config hash unchanged (V). Proposal: docs/probes/hash-classdata-2026-12-22.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Proposal approved by the coordinator
- [ ] #2 Config hash covers classdata (follow-up code card, after approval)
- [ ] #3 One commit moves every pin (gates.json config_hash, night-precheck PC_CFG)
- [ ] #4 Live check: after approval and the code card: effcfg --app prints a new hash that moves on a classdata edit; one commit moves gates.json (live check)
<!-- AC:END -->
