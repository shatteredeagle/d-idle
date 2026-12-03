---
id: TASK-1393
title: 'catalog-necromancer: offline build catalog for the Necromancer'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:17:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-necromancer"
no_milestone: "research catalog, docs only, consumed by catalogtool"
branch: agent/catalog
lane: next
owns:
  - "docs/research/build-catalog/necromancer.json"
  - "docs/research/build-catalog/sources-necromancer.md"
exclusive: []
contracts: []
result: "23 Necromancer builds in necromancer.json from Maxroll, Icy Veins, Arreat Summit, PureDiablo, Almar and Games Finder; docs only, not verified live (no game involved); no SCHEMA.md existed so the brief field list was followed."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: offline Necromancer build catalog for the catalogtool loader. Consumer: catalogtool. Done when: necromancer.json holds 10 or more sourced builds and the sources file lists pages read and blocked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 necromancer.json has 10 or more well-sourced builds
- [x] #2 sources-necromancer.md lists every page read and blocked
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
