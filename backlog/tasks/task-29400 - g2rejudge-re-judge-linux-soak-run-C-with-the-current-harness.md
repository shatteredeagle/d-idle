---
id: TASK-29400
title: 'g2rejudge: re-judge Linux soak run C with the current harness (2026-12-10)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 29400000
card: "g2rejudge"
branch: agent/g2rejudge
lane: next
no_milestone: "soak evidence record"
verified: U
owns:
  - "docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md"
exclusive: []
contracts: []
result: "Run C re-judged offline with the current macsoak.sh (TRIP_SHIPPED=1): 2-no-stall now PASS, 9-config UNKNOWN, 5-clean-stop still FAIL (tray helper survives didle stop, still alive 10 h later). Gate line stays PARTIAL. Docs only; nothing started."
evidence: "tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Re-judge run C of the rc bundle with the current harness and update the G2 line honestly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verdict-only output on a copy of run-C pasted into the doc
- [x] #2 the G2 line reflects the outcome (kept PARTIAL, reason stated)
<!-- AC:END -->
