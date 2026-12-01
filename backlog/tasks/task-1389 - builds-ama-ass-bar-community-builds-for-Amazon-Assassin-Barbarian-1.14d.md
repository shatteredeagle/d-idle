---
id: TASK-1389
title: 'builds-ama-ass-bar: community builds for Amazon, Assassin, Barbarian (1.14d)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:00:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 653000
card: "builds-ama-ass-bar"
branch: agent/builds-ama-ass-bar
lane: next
owns:
  - "docs/research/builds-amazon-assassin-barbarian-2026-11-30.md"
exclusive: []
contracts: []
merge_hash: "94436f429"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M. Why: user wants about 5 community builds per class to pull information from. Done when: doc committed with sources and scores.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc with about 5 builds per class, tagged claims, bot-suitability scores and summary table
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
