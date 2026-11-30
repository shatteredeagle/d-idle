---
id: TASK-1386
title: 'builds-sor-pal: community builds survey, Sorceress and Paladin'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:56:00Z'
updated_date: '2026-11-30T18:21:00Z'
labels:
  - docs
  - research
dependencies: []
priority: low
ordinal: 653000
card: "builds-sor-pal"
no_milestone: "docs-only research for the plan tables, no initiative"
branch: agent/builds-sor-pal
lane: next
owns:
  - "docs/research/builds-sorceress-paladin-2026-11-30.md"
exclusive: []
contracts: []
result: "Doc written, 10 builds with bot suitability; web research only, nothing verified live, no data changed; checks clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs only. Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc lists 5 Sorceress and 5 Paladin builds with skill order, stats, gear, respec, merc, bot suitability
- [x] #2 Summary table and fit-for-d.idle note present; claims tagged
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
