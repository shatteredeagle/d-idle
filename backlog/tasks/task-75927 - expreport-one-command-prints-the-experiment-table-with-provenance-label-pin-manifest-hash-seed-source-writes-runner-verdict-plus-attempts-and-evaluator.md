---
id: TASK-75927
title: >-
  expreport: one command prints the experiment table with provenance (label,
  pin, manifest hash, seed source, writes, runner verdict) plus attempts and
  evaluator
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T18:45:00Z'
updated_date: '2026-12-26T20:57:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69415000
card: "expreport"
no_milestone: "lab trust acceptance (c) provenance and (3) one command, owner 2026-12-26"
branch: agent/expreport
lane: next
verified: U
owns:
  - "tools/provingground/exp/report.py"
  - "tools/provingground/exp/report_test.py"
  - "tools/provingground/exp/README.md"
result: "report.py (provenance rows, Wilson kill/death, per-fight bootstrap medians of boss HP left, fight duration, potions used, attempts), report_test.py (6 tests pass), README.md; read-only check on both real folders OK; not verified live (no game)"
evidence: "python3 -I tools/provingground/exp/report_test.py; report.py on the live night and door bench E12"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
one command for the experiment table with provenance
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report.py prints one provenance row per run for a manifest night and a door bench with no hand assembly
- [x] #2 per group kills with Wilson, deaths, attempts, cancel causes; --evaluate and --json work
- [x] #3 report_test.py passes and the real nights read without error (read-only)
<!-- AC:END -->
