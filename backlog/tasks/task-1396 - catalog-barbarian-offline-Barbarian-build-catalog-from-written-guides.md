---
id: TASK-1396
title: 'catalog-barbarian: offline Barbarian build catalog from written guides'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:22:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-barbarian"
no_milestone: "docs-only research feeding the build catalog"
branch: agent/catalog
lane: next
owns:
  - "docs/research/build-catalog/barbarian.json"
  - "docs/research/build-catalog/sources-barbarian.md"
result: "16 Barbarian builds in barbarian.json from Maxroll, Icy Veins, PureDiablo, Arreat Summit; docs only, JSON parses and tags checked against the closed list; not verified live (docs only)"
evidence: "docs/research/build-catalog/sources-barbarian.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs only. Done when both files are committed and the checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 barbarian.json holds the Barbarian builds, each with sources
- [x] #2 sources-barbarian.md lists every page read and every page blocked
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
