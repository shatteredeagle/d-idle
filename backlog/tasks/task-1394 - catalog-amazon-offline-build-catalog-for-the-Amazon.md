---
id: TASK-1394
title: 'catalog-amazon: offline build catalog for the Amazon'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T18:18:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 654000
card: "catalog-amazon"
branch: agent/catalog-amazon
lane: next
owns:
  - "docs/research/build-catalog/amazon.json"
  - "docs/research/build-catalog/sources-amazon.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: offline build catalog for the Amazon from written guides. Done when: JSON valid, sources listed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 amazon.json catalog and sources-amazon.md written, tagged and sourced
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
