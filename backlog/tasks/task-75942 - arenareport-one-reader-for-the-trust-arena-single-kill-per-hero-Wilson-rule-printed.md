---
id: TASK-75942
title: 'arenareport: one reader for the trust arena (single kill, per hero, Wilson, rule printed)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T00:52:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69424000
card: "arenareport"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26i
lane: next
verified: U
partial: true
partial_reason: "card only, work not started"
result: "not started: card only"
owns:
  - "tools/provingground/arena.py"
  - "tools/provingground/arena_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Design card 4 (trust-arena-design.md). Reference reader: trust_read.py in the lab lead notes. Replaces exp/report.py for the arena (reportfix fixes report.py itself).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 per arm: started, harness faults, no-engage, leveler-kill, kills (runner GREEN) per started run with Wilson; per-hero table; DIFFERENT/NOT SEPARATED by p<0.05 and >=20 points; refuses mixed bot_sha256 or d2d_sha256; header calibration only, not evidence about play
- [ ] #2 tests replay a fixture shaped like doorbench-TRUST
<!-- AC:END -->
