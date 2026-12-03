---
id: TASK-1382
title: >-
  guides-ama-ass: community Amazon and Assassin leveling guides for 1.14d Normal
  to clvl 30
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:45:00Z'
updated_date: '2026-11-30T17:58:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 652000
card: "guides-ama-ass"
branch: agent/guides-ama-ass
lane: next
owns:
  - "docs/research/guides-amazon-assassin-2026-11-30.md"
exclusive: []
contracts: []
result: "Docs-only research, not verified live: Amazon and Assassin community tables (Maxroll, Icy Veins, Arreat Summit), compare table and ranked data changes, nothing applied."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user wants community-standard Amazon and Assassin leveling. Done when: the doc exists with sourced tables.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc with tagged SRC/CONSENSUS/DISAGREE claims, a compare-with-our-data table and ranked data changes (not applied)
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
