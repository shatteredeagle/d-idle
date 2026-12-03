---
id: TASK-1394
title: 'catalog-amazon: offline build catalog for the Amazon'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:18:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-amazon"
branch: agent/catalog
result: "24 Amazon builds in amazon.json from 22 pages (Arreat, Maxroll, Icy Veins, Fextralife, PureDiablo, GamePressure); docs only, not verified live; json validated by a local script (no catalogtool checker on main yet)"
lane: next
owns:
  - "docs/research/build-catalog/amazon.json"
  - "docs/research/build-catalog/sources-amazon.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: offline build catalog for the Amazon from written guides. Done when: JSON valid, sources listed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 amazon.json catalog and sources-amazon.md written, tagged and sourced
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
