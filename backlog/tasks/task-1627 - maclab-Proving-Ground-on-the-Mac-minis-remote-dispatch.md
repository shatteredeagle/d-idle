---
id: TASK-1627
title: 'maclab: Proving Ground on the Mac minis, remote dispatch'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-04T17:57:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 736000
card: "maclab"
no_milestone: "owner priority 2026-12-04, follow-up of macfleet"
branch: agent/maclab
lane: next
result: "Verified live on the M4 and M1: pallheld T18 Andariel seeds 560-562 killed with 0 deaths on the M4 in 101 s wall (3 slots) and on the worker host (933 s, busy); M1 one seed killed in 91 s; dispatcher labmac run/status/tail/cancel/fetch, capacity by memory pressure, D2D_USER_DIR fix in d2dinput and d2denv. Arena cell blocked identically on both hosts by a tree defect (potions given before clearinv), so AC 4 is partial: no arena numbers. Six staged chains stay on the worker host; new work routes to the Mac. Nightly on a Mac and the CI engine diagnosis not done (U). Also fixed: tools/mac/pg-mac.sh shared ONE d2bot build dir (PG_DIR) between jobs so a job could swap the binary under another; PG_DIR is now keyed by job id, checked in tools/mac/capacity-mac-test.sh (offline, ok)."
evidence: "docs/probes/mac-lab-prove-2026-12-04.md"
verify: live
partial: true
partial_reason: "criterion 4: the arena cell has no numbers (blocked by the kit-order defect, potions given before clearinv, since fixed on agent/arenagates/bossbehaviour); the pallheld T18 Andariel 3-seed part was proved live on the M4"
verified: U
owns:
  - "internal/d2denv/proc.go"
  - "internal/d2dinput/userdir.go"
  - "internal/d2dinput/userdir_test.go"
  - "internal/d2dinput/lifecycle.go"
  - "tools/mac"
  - "tools/labmac.sh"
  - "tools/macshims"
  - "tools/d2dslot.sh"
  - "tools/agentreap.sh"
  - "tools/provingground/run.sh"
  - "docs/process/mac-lab.md"
  - "docs/research/mac-lab-fleet-2026-12-04.md"
  - "docs/probes/mac-lab-prove-2026-12-04.md"
exclusive: []
contracts: []
updated_date: '2026-12-07 21:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner priority 2026-12-04, the testing lab runs on the Mac minis so the worker host is free. Done when: a lab job dispatches to the M4 with one command and its results come back (runbook docs/process/mac-lab.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2denv sets D2D_USER_DIR on darwin, tested
- [x] #2 Mac Proving Ground path: capacity, agentreap, bash 3.2 scripts
- [x] #3 Dispatcher tools/labmac.sh run/status/tail/cancel/fetch
- [ ] #4 Proved on the M4: pallheld T18 Andariel 3 seeds and one arena cell vs the worker host
- [x] #5 Runbook docs/process/mac-lab.md and ops patch branch
<!-- AC:END -->
