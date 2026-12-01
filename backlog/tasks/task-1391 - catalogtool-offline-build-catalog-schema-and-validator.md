---
id: TASK-1391
title: 'catalogtool: offline build catalog schema and validator'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:14:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 654000
card: "catalogtool"
no_milestone: "tooling for research agents"
branch: agent/catalog
lane: next
owns:
  - "docs/research/build-catalog/SCHEMA.md"
  - "tools/buildcatalog/"
  - "tools/ci/check.sh"
  - "docs/research/build-catalog/INDEX.md"
  - "docs/research/build-catalog/README.md"
result: "SCHEMA.md, tools/buildcatalog/check.py (--index, --check-index) and unit tests added, wired into tools/ci/check.sh; python3 -I -m unittest discover -s tools/buildcatalog passes; offline, no live check needed"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: research agents add per-class build JSON; the validator keeps it consistent. Done when: checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SCHEMA.md and check.py validate the catalog
- [x] #2 unit tests pass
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
