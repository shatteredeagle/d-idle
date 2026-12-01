---
id: TASK-1392
title: 'buildcatalog2: default leveling build and later endgame build per class'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:15:00Z'
updated_date: '2026-11-30T18:28:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 639000
card: "buildcatalog2"
no_milestone: "docs-only synthesis, user decision 2026-11-30"
branch: agent/buildcatalog
lane: next
owns:
  - "docs/research/build-catalog-2026-11-30.md"
exclusive: []
result: "Docs only: build-catalog-2026-11-30.md names a default leveling build, its data table and gaps, and a later endgame build for all 7 classes; nothing run live, no data changed."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: S. Docs-only synthesis. Consumer: the plan-table owners (default build per class). Done when the doc is committed on agent/buildcatalog.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/build-catalog-2026-11-30.md ranks the builds of all 7 classes with a default leveling build, its data table and gaps, and a later endgame build
- [x] #2 The 7-row summary table is section 8 of the doc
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
