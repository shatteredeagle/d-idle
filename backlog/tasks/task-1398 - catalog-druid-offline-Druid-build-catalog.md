---
id: TASK-1398
title: 'catalog-druid: offline Druid build catalog'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:25:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-druid"
no_milestone: "research docs for the build catalog initiative, no milestone fits"
branch: agent/catalog
lane: next
owns:
  - "docs/research/build-catalog/druid.json"
  - "docs/research/build-catalog/sources-druid.md"
exclusive: []
contracts: []
result: "druid.json: 16 Druid builds from Arreat Summit, Maxroll, Icy Veins and PureDiablo (all sourced, fetched in a browser 2026-11-30), sources-druid.md lists pages read and not read; docs only, not verified live; blocked_skills_needed now lists the shape-shifting, tornado and summoning rows the capability table marks no driver (integration branch agent/catalog)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: a source-backed offline build catalog for the Druid. Consumer: buildcatalog (internal/plandata/build-catalog.json). Done when: druid.json and sources-druid.md are committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 druid.json lists the Druid builds with sourced entries
- [x] #2 sources-druid.md lists pages read and not read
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
