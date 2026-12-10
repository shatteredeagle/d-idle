---
id: TASK-1383
title: >-
  guides-pal-bar: community Paladin and Barbarian leveling guides for 1.14d
  Normal to clvl 30
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:46:00Z'
updated_date: '2026-11-30T17:58:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 652000
card: "guides-pal-bar"
branch: agent/guides-pal-bar
lane: next
owns:
  - "docs/research/guides-paladin-barbarian-2026-11-30.md"
exclusive: []
contracts: []
result: "docs-only research, not verified live; community Paladin and Barbarian leveling, compare table, ranked changes, nothing applied; Radament is +1 skill (matches quest-points.json)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user wants community-standard Paladin and Barbarian leveling. Done when: doc committed with sources, compare table and at most 5 ranked changes per class.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc with tagged claims, a Compare-with-our-data table and ranked data changes (not applied)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
