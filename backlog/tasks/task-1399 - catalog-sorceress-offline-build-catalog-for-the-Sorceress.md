---
id: TASK-1399
title: 'catalog-sorceress: offline build catalog for the Sorceress'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:27:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-sorceress"
no_milestone: "tooling for research agents"
branch: agent/catalog
lane: next
result: "27 Sorceress build entries in sorceress.json validated with the catalogtool check.py (copied from agent/catalogtool); sources-sorceress.md lists pages read and not read; docs only, not verified live (no game)"
owns:
  - "docs/research/build-catalog/sorceress.json"
  - "docs/research/build-catalog/sources-sorceress.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs-only research catalog of Sorceress builds from written guides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sorceress.json has 27 validated build entries
- [x] #2 sources-sorceress.md lists pages read and blocked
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
