---
id: TASK-1397
title: 'catalogpal: Paladin offline build catalog'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:24:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 654000
card: "catalogpal"
no_milestone: "tooling for research agents"
branch: agent/catalog
lane: next
owns:
  - "docs/research/build-catalog/paladin.json"
  - "docs/research/build-catalog/sources-paladin.md"
exclusive: []
result: "paladin.json: 20 Paladin builds from Maxroll, Icy Veins, D2Runewizard, PureDiablo, Diablo Wiki, validated with tools/buildcatalog/check.py (from agent/catalogtool); sources-paladin.md lists pages read and unreadable. Docs only, not verified live."
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs only: written-guide Paladin builds as catalog entries. Done when both files are committed and validated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 paladin.json validates with tools/buildcatalog/check.py
- [x] #2 sources-paladin.md lists every page read and every page not readable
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
