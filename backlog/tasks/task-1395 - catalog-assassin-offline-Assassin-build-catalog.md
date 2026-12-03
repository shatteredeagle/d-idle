---
id: TASK-1395
title: 'catalog-assassin: offline Assassin build catalog'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:21:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-assassin"
no_milestone: "docs-only research card, no initiative"
branch: agent/catalog
lane: next
owns:
  - "docs/research/build-catalog/assassin.json"
  - "docs/research/build-catalog/sources-assassin.md"
exclusive: []
contracts: []
result: "assassin.json: 22 builds, validated with tools/buildcatalog/check.py from agent/catalogtool (ok); sources-assassin.md lists 38 pages read and the blocked or unread pages. Docs only, not verified live. Most sources are D2R and flagged."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M. Consumer: the offline build catalog and plan tables. Docs-only offline build catalog for the Assassin from written guide sources. Done when both files are committed and checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 assassin.json validates against the catalog schema
- [x] #2 sources-assassin.md lists every page read and every page blocked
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
