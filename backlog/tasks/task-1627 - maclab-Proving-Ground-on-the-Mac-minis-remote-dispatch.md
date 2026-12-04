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
dependencies: []
priority: high
ordinal: 736000
card: "maclab"
no_milestone: "owner priority 2026-12-04, follow-up of macfleet"
branch: agent/maclab
lane: next
verify: live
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2denv sets D2D_USER_DIR on darwin, tested
- [ ] #2 Mac Proving Ground path: capacity, agentreap, bash 3.2 scripts
- [ ] #3 Dispatcher tools/labmac.sh run/status/tail/cancel/fetch
- [ ] #4 Proved on the M4: pallheld T18 Andariel 3 seeds and one arena cell vs the worker host
- [ ] #5 Runbook docs/process/mac-lab.md and ops patch branch
<!-- AC:END -->
